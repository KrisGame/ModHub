package catalog

import (
	"sort"
	"strings"
	"time"

	"modhub/internal/domain"
	"modhub/internal/netx"
	"modhub/internal/storage"
)

type modrinthHashVersion struct {
	ID            string `json:"id"`
	ProjectID     string `json:"project_id"`
	VersionNumber string `json:"version_number"`
	Files         []struct {
		Filename string `json:"filename"`
		Primary  bool   `json:"primary"`
	} `json:"files"`
}

func lookupModrinthVersionsByHash(httpClient *netx.HTTPClient, hashes []string) (map[string]modrinthHashVersion, error) {
	var matched map[string]modrinthHashVersion
	err := httpClient.PostJSON(domain.ModrinthAPI+"/version_files", map[string]any{
		"hashes":    hashes,
		"algorithm": "sha1",
	}, nil, &matched)
	return matched, err
}

func LookupModrinthHashProjects(httpClient *netx.HTTPClient, hashes []string) map[string]string {
	projects := make(map[string]string)
	unique := make([]string, 0, len(hashes))
	seen := make(map[string]bool)
	for _, hash := range hashes {
		if !seen[hash] {
			seen[hash] = true
			unique = append(unique, hash)
		}
	}
	for start := 0; start < len(unique); start += 500 {
		end := min(start+500, len(unique))
		matched, err := lookupModrinthVersionsByHash(httpClient, unique[start:end])
		if err != nil {
			break
		}
		for hash, version := range matched {
			if version.ProjectID != "" {
				projects[hash] = version.ProjectID
			}
		}
	}
	return projects
}

func LookupInstalledHashesModrinth(httpClient *netx.HTTPClient, hashes []string, mcVer, loader string) map[string]any {
	clean := []string{}
	seen := map[string]struct{}{}
	for _, h := range hashes {
		s := strings.ToLower(strings.TrimSpace(h))
		if len(s) == 40 {
			if _, ok := seen[s]; !ok {
				seen[s] = struct{}{}
				clean = append(clean, s)
				if len(clean) >= 500 {
					break
				}
			}
		}
	}
	if len(clean) == 0 {
		return map[string]any{}
	}
	matched, err := lookupModrinthVersionsByHash(httpClient, clean)
	if err != nil || len(matched) == 0 {
		return map[string]any{}
	}
	latestByHash := map[string]struct {
		ID            string `json:"id"`
		VersionNumber string `json:"version_number"`
	}{}
	if mcVer != "" && loader != "" {
		keys := make([]string, 0, len(matched))
		for k := range matched {
			keys = append(keys, k)
		}
		_ = httpClient.PostJSON(domain.ModrinthAPI+"/version_files/update", map[string]any{
			"hashes":        keys,
			"algorithm":     "sha1",
			"loaders":       []string{strings.ToLower(loader)},
			"game_versions": []string{mcVer},
		}, nil, &latestByHash)
	}
	byProject := map[string]any{}
	for h, ver := range matched {
		if ver.ProjectID == "" {
			continue
		}
		fname := ""
		for _, f := range ver.Files {
			if f.Primary || fname == "" {
				fname = f.Filename
			}
		}
		hasUpdate := false
		latestNum := ver.VersionNumber
		if lat, ok := latestByHash[h]; ok && lat.ID != "" && lat.ID != ver.ID {
			hasUpdate = true
			if lat.VersionNumber != "" {
				latestNum = lat.VersionNumber
			}
		}
		byProject[ver.ProjectID] = map[string]any{
			"installed_version_id":     ver.ID,
			"installed_version_number": ver.VersionNumber,
			"has_update":               hasUpdate,
			"latest_version_number":    latestNum,
			"filename":                 fname,
		}
	}
	return byProject
}

func BuildBrowserSnapshot(db *storage.Database, indexVersion int64) map[string]any {
	typesMap := map[string][]domain.ProjectCard{}
	mergedCounts := map[string]int{}
	for _, ct := range []string{"mod", "resourcepack", "shader", "datapack"} {
		raw := db.GetCatalogItemsByType(ct, 600)
		merged := MergeItems(raw, true)
		sort.SliceStable(merged, func(i, j int) bool { return merged[i].Downloads > merged[j].Downloads })
		typesMap[ct] = merged
		mergedCounts[ct] = len(merged)
	}
	return map[string]any{
		"ok":              true,
		"delta":           false,
		"index_version":   indexVersion,
		"generated_at":    float64(time.Now().Unix()),
		"counts":          mergedCounts,
		"platform_counts": db.PlatformCountsByType(),
		"types":           typesMap,
	}
}
