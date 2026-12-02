package app

import (
	"context"

	"modhub/internal/catalog"
	"modhub/internal/domain"
	"modhub/internal/instances"
	"modhub/internal/security"
)

func (c *Container) InstanceCatalogMatches(ctx context.Context, id, contentType string) (map[string]domain.ProjectCard, error) {
	cfKey := security.SanitizeCFKey(c.GetConfig().CurseForgeAPIKey)
	hashesByFile, err := c.Instances.CatalogFileHashes(ctx, id, contentType, cfKey != "")
	if err != nil {
		return nil, err
	}
	client := c.HTTP.WithContext(ctx)
	matches := make(map[string]domain.ProjectCard)
	hashes := make([]string, 0, len(hashesByFile))
	for _, hash := range hashesByFile {
		hashes = append(hashes, hash.SHA1)
	}
	projectByHash := catalog.LookupModrinthHashProjects(client, hashes)
	ids := make([]string, 0, len(projectByHash))
	seen := make(map[string]bool)
	for _, id := range projectByHash {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	projects := catalog.GetModrinthProjectsBatch(client, ids)
	byID := make(map[string]domain.ProjectCard, len(projects))
	for id, project := range projects {
		card := catalog.FormatMRFullProject(project, "")
		if card.ContentType == contentType {
			byID[id] = catalog.MergeItems([]domain.RawProjectCard{card}, true)[0]
		}
	}
	for filename, hash := range hashesByFile {
		if card, ok := byID[projectByHash[hash.SHA1]]; ok {
			matches[filename] = card
		}
	}
	if cfKey != "" {
		matchCurseForgeFiles(c, ctx, cfKey, contentType, hashesByFile, matches)
	}
	return matches, nil
}

func matchCurseForgeFiles(c *Container, ctx context.Context, key, contentType string, files map[string]instances.CatalogFileHash, matches map[string]domain.ProjectCard) {
	seen := make(map[uint32]bool)
	fingerprints := make([]uint32, 0)
	for name, file := range files {
		if _, found := matches[name]; found || file.Fingerprint == nil || seen[*file.Fingerprint] {
			continue
		}
		seen[*file.Fingerprint] = true
		fingerprints = append(fingerprints, *file.Fingerprint)
	}
	client := c.HTTP.WithContext(ctx)
	found := catalog.LookupCFHashProjects(client, key, fingerprints)
	projectByName := make(map[string]int)
	ids := make([]int, 0)
	seenIDs := make(map[int]bool)
	for name, file := range files {
		if _, found := matches[name]; found || file.Fingerprint == nil {
			continue
		}
		id := 0
		for _, match := range found[*file.Fingerprint] {
			if match.Size != file.Size || (match.SHA1 != "" && file.SHA1 != match.SHA1) {
				continue
			}
			if id != 0 && id != match.ProjectID {
				id = 0
				break
			}
			id = match.ProjectID
		}
		if id == 0 {
			continue
		}
		projectByName[name] = id
		if !seenIDs[id] {
			seenIDs[id] = true
			ids = append(ids, id)
		}
	}
	cards := make(map[int]domain.ProjectCard)
	for id, mod := range catalog.GetCFModsBatch(client, key, ids) {
		card := catalog.FormatCFModCard(mod, "", false)
		if card != nil && card.ContentType == contentType {
			cards[id] = catalog.MergeItems([]domain.RawProjectCard{*card}, true)[0]
		}
	}
	for name, id := range projectByName {
		if card, found := cards[id]; found {
			matches[name] = card
		}
	}
}
