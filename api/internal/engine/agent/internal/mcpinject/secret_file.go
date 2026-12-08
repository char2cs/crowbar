package mcpinject

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	secretDirMode  os.FileMode = 0o700
	secretFileMode os.FileMode = 0o600
	tempSuffix                 = ".tmp"
)

func writeSecret(
	path string,
	content []byte,
) error {
	if err := os.MkdirAll(filepath.Dir(path), secretDirMode); err != nil {
		return fmt.Errorf("mcpinject: write %s: %w", filepath.Base(path), err)
	}
	temp := path + tempSuffix
	if err := os.WriteFile(temp, content, secretFileMode); err != nil {
		return fmt.Errorf("mcpinject: write %s: %w", filepath.Base(path), err)
	}
	if err := os.Rename(temp, path); err != nil {
		return fmt.Errorf("mcpinject: write %s: %w", filepath.Base(path), err)
	}
	return nil
}
