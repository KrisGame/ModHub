package catalog

import (
	"fmt"
	"strings"

	"modhub/internal/domain"
	"modhub/internal/netx"
)

type CFHashMatch struct {
	ProjectID int
	Size      int64
	SHA1      string
}

func LookupCFHashProjects(client *netx.HTTPClient, key string, fingerprints []uint32) map[uint32][]CFHashMatch {
	matches := make(map[uint32][]CFHashMatch)
	for start := 0; start < len(fingerprints); start += 100 {
		end := min(start+100, len(fingerprints))
		var response struct {
			Data struct {
				ExactMatches []struct {
					File struct {
						ID          int    `json:"modId"`
						Size        int64  `json:"fileLength"`
						Fingerprint uint32 `json:"fileFingerprint"`
						Hashes      []struct {
							Value string `json:"value"`
							Algo  int    `json:"algo"`
						} `json:"hashes"`
					} `json:"file"`
				} `json:"exactMatches"`
			} `json:"data"`
		}
		endpoint := fmt.Sprintf("%s/fingerprints/%d", domain.CurseForgeAPI, domain.CurseForgeGameID)
		err := client.PostJSON(endpoint, map[string][]uint32{"fingerprints": fingerprints[start:end]}, map[string]string{"x-api-key": key}, &response)
		if err != nil {
			break
		}
		for _, match := range response.Data.ExactMatches {
			file := match.File
			if file.ID <= 0 {
				continue
			}
			project := CFHashMatch{ProjectID: file.ID, Size: file.Size}
			for _, hash := range file.Hashes {
				if hash.Algo == 1 {
					project.SHA1 = strings.ToLower(hash.Value)
					break
				}
			}
			matches[file.Fingerprint] = append(matches[file.Fingerprint], project)
		}
	}
	return matches
}
