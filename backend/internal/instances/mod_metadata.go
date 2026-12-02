package instances

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	modManifestMaxBytes = 512 * 1024
	modIconMaxBytes     = 256 * 1024
	modIconMaxDimension = 1024
)

type jarModMetadata struct {
	id          string
	name        string
	version     string
	description string
	authors     []string
	iconPaths   []string
}

func enrichInstalledMod(filename string, mod *InstalledModRef) {
	info, err := os.Lstat(filename)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	archive, err := zip.OpenReader(filename)
	if archive == nil {
		return
	}
	defer archive.Close()
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return
	}

	metadata, ok := readJarModMetadata(&archive.Reader)
	if !ok {
		return
	}
	mod.Recognized = true
	mod.Name = boundedModText(metadata.name, 256)
	if mod.Name == "" {
		mod.Name = boundedModText(metadata.id, 256)
	}
	mod.Version = boundedModText(metadata.version, 128)
	mod.Description = boundedModText(metadata.description, 8192)
	for _, name := range metadata.authors {
		if name = boundedModText(name, 128); name != "" {
			mod.Authors = append(mod.Authors, name)
			if len(mod.Authors) == 32 {
				break
			}
		}
	}
	for _, iconPath := range metadata.iconPaths {
		// Some manifests use an explicit archive-relative dot prefix.
		iconPath = strings.TrimPrefix(strings.TrimSpace(iconPath), "./")
		mod.IconDataURL = readJarModIcon(&archive.Reader, iconPath)
		if mod.IconDataURL != "" {
			break
		}
	}
}

func boundedModText(text string, limit int) string {
	text = strings.TrimSpace(text)
	for i := range text {
		if limit == 0 {
			return text[:i]
		}
		limit--
	}
	return text
}

func readJarModMetadata(archive *zip.Reader) (jarModMetadata, bool) {
	for _, manifest := range []string{"fabric.mod.json", "quilt.mod.json", "META-INF/neoforge.mods.toml", "META-INF/mods.toml"} {
		data := readJarModEntry(archive, manifest, modManifestMaxBytes)
		if len(data) == 0 {
			continue
		}

		var metadata jarModMetadata
		switch manifest {
		case "fabric.mod.json":
			metadata = readFabricModMetadata(data)
		case "quilt.mod.json":
			metadata = readQuiltModMetadata(data)
		default:
			metadata = readForgeModMetadata(data)
			if strings.Contains(metadata.version, "${file.jarVersion}") {
				version := readJarImplementationVersion(readJarModEntry(archive, "META-INF/MANIFEST.MF", modManifestMaxBytes))
				if version == "" {
					metadata.version = ""
				} else {
					metadata.version = strings.ReplaceAll(metadata.version, "${file.jarVersion}", version)
				}
			}
		}
		if strings.TrimSpace(metadata.id) != "" {
			return metadata, true
		}
	}
	return jarModMetadata{}, false
}

func readFabricModMetadata(data []byte) jarModMetadata {
	var manifest struct {
		ID          string
		Name        string
		Version     string
		Description string
		Authors     []json.RawMessage
		Icon        json.RawMessage
	}
	if json.Unmarshal(data, &manifest) != nil {
		return jarModMetadata{}
	}
	metadata := jarModMetadata{
		id: manifest.ID, name: manifest.Name, version: manifest.Version,
		description: manifest.Description, iconPaths: jsonModIconPaths(manifest.Icon),
	}
	for _, author := range manifest.Authors {
		var name string
		if json.Unmarshal(author, &name) != nil {
			var person struct{ Name string }
			if json.Unmarshal(author, &person) != nil {
				continue
			}
			name = person.Name
		}
		metadata.authors = append(metadata.authors, name)
	}
	return metadata
}

func readQuiltModMetadata(data []byte) jarModMetadata {
	var manifest struct {
		Loader struct {
			ID       string
			Version  string
			Metadata struct {
				Name         string
				Description  string
				Contributors map[string]json.RawMessage
				Icon         json.RawMessage
			}
		} `json:"quilt_loader"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return jarModMetadata{}
	}
	loader := manifest.Loader
	metadata := jarModMetadata{
		id: loader.ID, name: loader.Metadata.Name, version: loader.Version,
		description: loader.Metadata.Description, iconPaths: jsonModIconPaths(loader.Metadata.Icon),
	}
	for name := range loader.Metadata.Contributors {
		metadata.authors = append(metadata.authors, name)
	}
	sort.Strings(metadata.authors)
	return metadata
}

func jsonModIconPaths(raw json.RawMessage) []string {
	var path string
	if json.Unmarshal(raw, &path) == nil {
		return []string{path}
	}
	var paths map[string]string
	if json.Unmarshal(raw, &paths) != nil {
		return nil
	}
	type icon struct {
		size int
		path string
	}
	icons := make([]icon, 0, len(paths))
	for key, path := range paths {
		size, err := strconv.Atoi(key)
		if err == nil && size > 0 {
			icons = append(icons, icon{size, path})
		}
	}
	// Prefer the smallest image at or above the display target.
	const target = 128
	sort.Slice(icons, func(i, j int) bool {
		a, b := icons[i], icons[j]
		if a.size == b.size {
			return a.path < b.path
		}
		if a.size < target && b.size < target {
			return a.size > b.size
		}
		return a.size >= target && (b.size < target || a.size < b.size)
	})
	pathsInOrder := make([]string, 0, min(len(icons), 4))
	for _, icon := range icons[:cap(pathsInOrder)] {
		pathsInOrder = append(pathsInOrder, icon.path)
	}
	return pathsInOrder
}

func readJarModEntry(archive *zip.Reader, name string, limit uint64) []byte {
	for _, entry := range archive.File {
		if entry.Name != name {
			continue
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 > limit {
			return nil
		}
		reader, err := entry.Open()
		if err != nil {
			return nil
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, int64(limit)+1))
		if err == nil && uint64(len(data)) <= limit {
			return data
		}
		return nil
	}
	return nil
}

func readJarModIcon(archive *zip.Reader, name string) string {
	if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
		return ""
	}
	data := readJarModEntry(archive, name, modIconMaxBytes)
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > modIconMaxDimension || config.Height > modIconMaxDimension {
		return ""
	}
	if format != "png" && format != "jpeg" {
		return ""
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return ""
	}
	return "data:image/" + format + ";base64," + base64.StdEncoding.EncodeToString(data)
}
