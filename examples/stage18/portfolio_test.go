package stage18

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArtifacts(t *testing.T) {
	dir := t.TempDir()
	if Check(dir) == nil {
		t.Fatal("empty portfolio accepted")
	}
	for _, name := range []string{"architecture.md", "evaluation.json", "limitations.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Check(dir); err != nil {
		t.Fatal(err)
	}
}
