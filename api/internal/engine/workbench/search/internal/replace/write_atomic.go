package replace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const tempPrefix = ".crowbar-replace-"

func writeAtomic(
	dst string,
	content string,
	originalMode os.FileMode,
) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(dst), tempPrefix+"*")
	if err != nil {
		return fmt.Errorf("replace: create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmpName))
		}
	}()

	if _, writeErr := tmp.WriteString(content); writeErr != nil {
		return errors.Join(fmt.Errorf("replace: write temp: %w", writeErr), tmp.Close())
	}
	if closeErr := tmp.Close(); closeErr != nil {
		return fmt.Errorf("replace: close temp: %w", closeErr)
	}
	if chmodErr := os.Chmod(tmpName, originalMode); chmodErr != nil {
		return fmt.Errorf("replace: chmod %s: %w", tmpName, chmodErr)
	}
	if renameErr := os.Rename(tmpName, dst); renameErr != nil {
		return fmt.Errorf("replace: rename: %w", renameErr)
	}
	return nil
}
