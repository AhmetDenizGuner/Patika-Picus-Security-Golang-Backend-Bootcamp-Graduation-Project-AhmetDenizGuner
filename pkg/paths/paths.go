package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

// Find looks for a project file or folder, such as "config/app.local.yaml", in the
// working directory and then in each parent directory. This lets the app be started
// from any folder in the project.
func Find(relativePath string) (string, error) {
	start, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for dir := start; ; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, filepath.FromSlash(relativePath))
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
		if dir == filepath.Dir(dir) {
			return "", fmt.Errorf("%s not found in %s or any parent directory", relativePath, start)
		}
	}
}
