package instances

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type CatalogFileHash struct {
	SHA1        string
	Fingerprint *uint32
	Size        int64
}

// CatalogFileHashes identifies regular installed archives, including disabled ones.
func (m *Manager) CatalogFileHashes(ctx context.Context, id, contentType string, includeFingerprint bool) (map[string]CatalogFileHash, error) {
	var folder, extension string
	switch contentType {
	case "mod":
		folder, extension = "mods", ".jar"
	case "resourcepack":
		folder, extension = "resourcepacks", ".zip"
	case "shader":
		folder, extension = "shaderpacks", ".zip"
	default:
		return nil, ErrInvalidInput
	}

	inst, err := m.Get(id)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(inst.GameDir, folder)
	hashes := make(map[string]CatalogFileHash)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return hashes, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasSuffix(strings.TrimSuffix(strings.ToLower(name), ".disabled"), extension) {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := entry.Info()
		if err != nil {
			continue
		}
		sha1, err := fileSHA1(path)
		if err != nil {
			continue
		}
		hash := CatalogFileHash{SHA1: sha1, Size: info.Size()}
		if includeFingerprint {
			if fingerprint, err := curseForgeFingerprint(ctx, path); err == nil {
				hash.Fingerprint = &fingerprint
			}
		}
		hashes[name] = hash
	}
	return hashes, nil
}
