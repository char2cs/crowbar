package bundle

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (v *bundleVersions) Installed() (
	ids []extension.ID,
	err error,
) {
	entries, err := os.ReadDir(v.home)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		id, named := installedID(entry)
		if named && v.hasPointer(id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (v *bundleVersions) hasPointer(
	id extension.ID,
) bool {
	_, err := os.Stat(filepath.Join(v.idDir(id), pointerName))
	return err == nil
}

func installedID(
	entry os.DirEntry,
) (
	id extension.ID,
	named bool,
) {
	if !entry.IsDir() || !usableSegment(entry.Name()) {
		return "", false
	}
	id, err := extension.NewID(entry.Name())
	return id, err == nil
}
