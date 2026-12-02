package instances

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCurseForgeFingerprintVectors(t *testing.T) {
	vectors := []struct {
		input string
		want  uint32
	}{
		{"", 1540447798},
		{"a", 626045324},
		{"a b", 1692487918},
		{"a\tb\nc", 1621425345},
		{"a\rb\tc d", 3376380438},
		{"a\r\nb c\tde", 3469237630},
	}
	path := filepath.Join(t.TempDir(), "sample.jar")
	for _, vector := range vectors {
		if err := os.WriteFile(path, []byte(vector.input), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := curseForgeFingerprint(context.Background(), path)
		if err != nil || got != vector.want {
			t.Fatalf("fingerprint(%q) = %d, %v; want %d", vector.input, got, err, vector.want)
		}
	}
}
