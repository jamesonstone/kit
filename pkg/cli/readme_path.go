package cli

import (
	"fmt"
	"os"
	"strings"
)

// readmePathIn keeps the name of an existing root README on both
// case-sensitive and case-insensitive filesystems.
func readmePathIn(root string) (string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", fmt.Errorf("read root directory for README: %w", err)
	}
	var name string
	for _, entry := range entries {
		if !strings.EqualFold(entry.Name(), readmePath) {
			continue
		}
		if name != "" {
			return "", fmt.Errorf("multiple README.md capitalization variants in the project root")
		}
		name = entry.Name()
	}
	if name == "" {
		return readmePath, nil
	}
	return name, nil
}
