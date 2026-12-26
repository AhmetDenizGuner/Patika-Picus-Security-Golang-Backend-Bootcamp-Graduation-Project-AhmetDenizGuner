package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindProjectFiles(t *testing.T) {
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(original)

	files := []string{
		"config/app.local.yaml",
		"resources/category.csv",
		"resources/products.csv",
		"resources/uploaded",
	}

	// project root, cmd/app and this package's own folder
	root := filepath.Join(original, "..", "..")
	for _, dir := range []string{root, filepath.Join(root, "cmd", "app"), original} {
		if err := os.Chdir(dir); err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			got, err := Find(file)
			if err != nil {
				t.Errorf("from %s: %v", dir, err)
				continue
			}
			if want := filepath.Join(root, filepath.FromSlash(file)); got != want {
				t.Errorf("from %s: got %s, want %s", dir, got, want)
			}
		}
	}
}

func TestFindMissingFile(t *testing.T) {
	if _, err := Find("config/does-not-exist.yaml"); err == nil {
		t.Error("expected an error for a missing file")
	}
}
