package app

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"modhub/internal/domain"
	"modhub/internal/instances"
	"modhub/internal/storage"
)

type catalogTestTransport func(*http.Request) (*http.Response, error)

func (transport catalogTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func TestInstanceCatalogMatchesUsesExactProviderMatches(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenDatabase(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	container := NewContainer(dir, db)
	defer container.Close()
	container.SetConfigForTest(domain.AppConfig{CurseForgeAPIKey: "test-key"})
	profile, err := container.Instances.Create(instances.CreateInstanceRequest{Name: "Catalog test"})
	if err != nil {
		t.Fatal(err)
	}

	local := map[string]string{
		"renamed.jar.disabled": "modrinth",
		"curse.jar":            "abcd e",
		"wrong-sha.jar":        "abc de",
		"local.jar":            "unmatched",
	}
	for name, content := range local {
		if err := os.WriteFile(filepath.Join(profile.GameDir, "mods", name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sha := func(content string) string { return fmt.Sprintf("%x", sha1.Sum([]byte(content))) }
	modrinthSHA := sha(local["renamed.jar.disabled"])
	curseSHA := sha(local["curse.jar"])

	container.HTTP.SetAPIClient(&http.Client{Transport: catalogTestTransport(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Host + req.URL.Path {
		case "api.modrinth.com/v2/version_files":
			var payload struct {
				Hashes    []string `json:"hashes"`
				Algorithm string   `json:"algorithm"`
			}
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				return nil, err
			}
			if payload.Algorithm != "sha1" || len(payload.Hashes) != len(local) || !slices.Contains(payload.Hashes, modrinthSHA) {
				return nil, fmt.Errorf("unexpected Modrinth hash payload: %+v", payload)
			}
			body = fmt.Sprintf(`{"%s":{"id":"Version1","project_id":"AbCdEf12"}}`, modrinthSHA)
		case "api.modrinth.com/v2/projects":
			if got := req.URL.Query().Get("ids"); got != `["AbCdEf12"]` {
				return nil, fmt.Errorf("unexpected Modrinth project IDs: %s", got)
			}
			body = `[{"id":"AbCdEf12","slug":"matched-project","project_type":"mod","title":"Modrinth Project","icon_url":"https://cdn.modrinth.com/icon.png"}]`
		case "api.curseforge.com/v1/fingerprints/432":
			var payload struct {
				Fingerprints []uint32 `json:"fingerprints"`
			}
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				return nil, err
			}
			const curseFingerprint = 3469237630
			if req.Header.Get("x-api-key") != "test-key" || len(payload.Fingerprints) != 2 || !slices.Contains(payload.Fingerprints, curseFingerprint) {
				return nil, fmt.Errorf("unexpected CurseForge fingerprint payload: %+v", payload)
			}
			// Return incorrect same-size SHA-1 matches before accepting the genuine file.
			body = fmt.Sprintf(`{"data":{"exactMatches":[{"file":{"modId":33,"fileLength":6,"fileFingerprint":%[1]d,"hashes":[{"algo":1,"value":"wrong"}]}},{"file":{"modId":42,"fileLength":6,"fileFingerprint":%[1]d,"hashes":[{"algo":1,"value":"%[2]s"}]}}]}}`, curseFingerprint, strings.ToUpper(curseSHA))
		case "api.curseforge.com/v1/mods":
			var payload struct {
				IDs []int `json:"modIds"`
			}
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				return nil, err
			}
			if !slices.Equal(payload.IDs, []int{42}) {
				return nil, fmt.Errorf("unexpected CurseForge project IDs: %v", payload.IDs)
			}
			body = `{"data":[{"id":42,"classId":6,"name":"CurseForge Project","slug":"curseforge-project","logo":{"thumbnailUrl":"https://media.forgecdn.net/icon.png"}}]}`
		default:
			return nil, fmt.Errorf("unexpected catalog request: %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})})

	matches, err := container.InstanceCatalogMatches(context.Background(), profile.ID, "mod")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 {
		t.Fatalf("got %d matches, want 2: %+v", len(matches), matches)
	}
	for name, want := range map[string]struct{ title, platform, id string }{
		"renamed.jar.disabled": {"Modrinth Project", "modrinth", "AbCdEf12"},
		"curse.jar":            {"CurseForge Project", "curseforge", "42"},
	} {
		project := matches[name]
		if project.Title != want.title || project.IconURL == "" || len(project.Sources) != 1 ||
			project.Sources[0].Platform != want.platform || project.Sources[0].ID != want.id {
			t.Errorf("unexpected project for %s: %+v", name, project)
		}
	}
}
