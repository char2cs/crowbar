package bundle

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func (u *Unpacker) Recover() error {
	entries, err := os.ReadDir(u.home)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if entry.IsDir() {
			failures = append(failures, sweep(filepath.Join(u.home, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func sweep(
	dir string,
) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if isLeftover(entry.Name()) {
			failures = append(failures, os.RemoveAll(filepath.Join(dir, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func isLeftover(
	name string,
) bool {
	return strings.HasPrefix(name, partialPrefix) || strings.HasPrefix(name, tempPrefix)
}
