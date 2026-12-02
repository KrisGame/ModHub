package instances

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestInstalledModSnapshotsTrackSameSizeReplacement(t *testing.T) {
	manager, _, _ := setupTestInstanceManager(t, nil)
	instance, err := manager.Create(CreateInstanceRequest{Name: "Mod replacement"})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(instance.GameDir, "mods", "same.jar")
	mods := NewMods(manager, nil, nil)
	var firstSize int64
	for i, version := range []string{"1.0", "2.0"} {
		writeMetadataTestJar(t, path, map[string][]byte{
			"fabric.mod.json": []byte(`{"id":"demo","version":"` + version + `"}`),
		})
		modified := time.Unix(1_750_000_000, int64(i)*100*int64(time.Millisecond))
		if err := os.Chtimes(path, modified, modified); err != nil {
			t.Fatal(err)
		}
		snapshot, err := manager.Get(instance.ID)
		if err != nil || len(snapshot.InstalledMods) != 1 {
			t.Fatalf("expected one mod in instance snapshot, got %v, %v", snapshot.InstalledMods, err)
		}
		files, err := mods.List(instance.ID)
		if err != nil || len(files) != 1 {
			t.Fatalf("expected one mod in enriched mod list, got %v, %v", files, err)
		}
		if snapshot.InstalledMods[0].ModifiedAtMS != modified.UnixMilli() || files[0].ModifiedAtMS != modified.UnixMilli() || files[0].Version != version {
			t.Fatalf("replacement missing from snapshot or enriched list: %v, %v", snapshot.InstalledMods, files)
		}
		if i == 0 {
			firstSize = files[0].Size
		} else if files[0].Size != firstSize {
			t.Fatalf("test fixture changed file size: %d != %d", files[0].Size, firstSize)
		}
	}
}

func TestInstalledModsListReadsJarMetadata(t *testing.T) {
	manager, _, _ := setupTestInstanceManager(t, nil)
	instance, err := manager.Create(CreateInstanceRequest{Name: "Mod metadata test"})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(instance.GameDir, "mods")
	icon := testModPNG(t, 24)
	writeMetadataTestJar(t, filepath.Join(dir, "a-fabric.jar.disabled"), map[string][]byte{
		"fabric.mod.json":      []byte(`{"id":"demo","name":"Demo Mod","version":"1.0","description":"Example","authors":["First",{"name":"Second"}],"icon":{"128":"missing.png","64":"./assets/demo/icon.png","32":"another.png"}}`),
		"assets/demo/icon.png": icon,
	})
	writeMetadataTestJar(t, filepath.Join(dir, "b-quilt.jar"), map[string][]byte{
		"quilt.mod.json": []byte(`{"quilt_loader":{"id":"demo_quilt","version":"2.1","metadata":{"description":"Quilt only","contributors":{"Zoe":"Developer","Alex":["Owner"]},"icon":"quilt.png"}}}`),
		"quilt.png":      icon,
	})
	forge := "[[mods]] # main mod\nmodId='demo_forge'\nversion=\"${file.jarVersion}\"\ndisplayName=\"Demo # Forge\"\nauthors='One, Two'\nlogoFile='forge.png'\ndescription='''\nFirst line\n[[not_a_header]]\nSecond line'''\n[[dependencies.demo_forge]]\nmodId='dependency'\n"
	writeMetadataTestJar(t, filepath.Join(dir, "c-forge.jar"), map[string][]byte{
		"META-INF/mods.toml":   []byte(forge),
		"META-INF/MANIFEST.MF": []byte("Manifest-Version: 1.0\r\nImplementation-Version: 3.\r\n 2\r\n\r\n"),
		"forge.png":            icon,
	})
	neoForge := "[[mods]]\nmodId='demo_neo'\nversion='4.4'\ndisplayName=\"Demo \\\"NeoForge\\\"\"\ndescription=\"\"\"\nFirst \\\n    joined and \"quoted\"\nsecond\"\"\""
	writeMetadataTestJar(t, filepath.Join(dir, "d-neoforge.jar"), map[string][]byte{
		"META-INF/neoforge.mods.toml": []byte(neoForge),
	})
	if err := os.WriteFile(filepath.Join(dir, "e-broken.jar"), []byte("not a JAR"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeMetadataTestJar(t, filepath.Join(dir, "f-invalid.jar"), map[string][]byte{
		"fabric.mod.json":    []byte(`{"id":"broken","name":`),
		"META-INF/mods.toml": []byte("[[mods]]\nmodId='broken'\ndescription='''unterminated"),
	})

	mods, err := NewMods(manager, nil, nil).List(instance.ID)
	if err != nil || len(mods) != 6 {
		t.Fatalf("List returned %d mods, err = %v", len(mods), err)
	}
	wantIcon := "data:image/png;base64," + base64.StdEncoding.EncodeToString(icon)
	want := []InstalledModRef{
		{Filename: "a-fabric.jar.disabled", Recognized: true, Name: "Demo Mod", Version: "1.0", Description: "Example", Authors: []string{"First", "Second"}, IconDataURL: wantIcon},
		{Filename: "b-quilt.jar", Enabled: true, Recognized: true, Name: "demo_quilt", Version: "2.1", Description: "Quilt only", Authors: []string{"Alex", "Zoe"}, IconDataURL: wantIcon},
		{Filename: "c-forge.jar", Enabled: true, Recognized: true, Name: "Demo # Forge", Version: "3.2", Description: "First line\n[[not_a_header]]\nSecond line", Authors: []string{"One", "Two"}, IconDataURL: wantIcon},
		{Filename: "d-neoforge.jar", Enabled: true, Recognized: true, Name: "Demo \"NeoForge\"", Version: "4.4", Description: "First joined and \"quoted\"\nsecond"},
		{Filename: "e-broken.jar", Enabled: true},
		{Filename: "f-invalid.jar", Enabled: true},
	}
	for i, got := range mods {
		expected := want[i]
		if got.Size <= 0 || got.Filename != expected.Filename || got.Enabled != expected.Enabled || got.Recognized != expected.Recognized ||
			got.Name != expected.Name || got.Version != expected.Version || got.Description != expected.Description ||
			!slices.Equal(got.Authors, expected.Authors) || got.IconDataURL != expected.IconDataURL {
			t.Errorf("mod %d differs from expected: %+v", i, got)
		}
	}
}

func TestInstalledModRejectsUnsafeJarIcons(t *testing.T) {
	t.Setenv("GODEBUG", "zipinsecurepath=0")
	icon := testModPNG(t, 24)
	oversized := append(bytes.Clone(icon), make([]byte, modIconMaxBytes)...)
	for _, tt := range []struct {
		name     string
		iconPath string
		icon     []byte
	}{
		{name: "absolute", iconPath: "/icon.png", icon: icon},
		{name: "traversal", iconPath: "assets/../icon.png", icon: icon},
		{name: "backslash", iconPath: `assets\icon.png`, icon: icon},
		{name: "drive", iconPath: "C:/icon.png", icon: icon},
		{name: "SVG", iconPath: "icon.png", icon: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)},
		{name: "truncated PNG", iconPath: "icon.png", icon: icon[:38]},
		{name: "oversized entry", iconPath: "icon.png", icon: oversized},
		{name: "oversized dimensions", iconPath: "icon.png", icon: testModPNG(t, modIconMaxDimension+1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			metadata, err := json.Marshal(map[string]string{"id": "safe", "name": "Safety fixture", "icon": tt.iconPath})
			if err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(t.TempDir(), "fixture.jar")
			writeMetadataTestJar(t, file, map[string][]byte{"fabric.mod.json": metadata, tt.iconPath: tt.icon})
			var mod InstalledModRef
			enrichInstalledMod(file, &mod)
			if !mod.Recognized || mod.Name != "Safety fixture" || mod.IconDataURL != "" {
				t.Fatalf("unexpected metadata: %+v", mod)
			}
		})
	}
}

func TestInstalledModRejectsOversizedManifest(t *testing.T) {
	file := filepath.Join(t.TempDir(), "fixture.jar")
	manifest := `{"id":"oversized"}` + strings.Repeat(" ", modManifestMaxBytes)
	writeMetadataTestJar(t, file, map[string][]byte{"fabric.mod.json": []byte(manifest)})
	var mod InstalledModRef
	enrichInstalledMod(file, &mod)
	if mod.Recognized {
		t.Fatalf("oversized manifest recognized: %+v", mod)
	}
}

func testModPNG(t *testing.T, width int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, 16))
	img.Set(0, 0, color.RGBA{R: 80, G: 150, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeMetadataTestJar(t *testing.T, filename string, entries map[string][]byte) {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for name, content := range entries {
		entry, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}
