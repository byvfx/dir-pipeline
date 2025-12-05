package fs

import (
	"fmt"
	"os"
	"path/filepath"
)

// CreateDirectories creates all directories in the structure slice
// under the given base path. If quiet is false, it prints each
// directory as it's created.
func CreateDirectories(basePath string, structure []string, quiet bool) error {
	for _, dir := range structure {
		fullPath := filepath.Join(basePath, dir)

		if err := os.MkdirAll(fullPath, 0755); err != nil {
			return fmt.Errorf("failed to create %s: %w", fullPath, err)
		}

		if !quiet {
			fmt.Printf("  Created: %s\n", fullPath)
		}
	}

	return nil
}
