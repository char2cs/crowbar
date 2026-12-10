package bundle

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (v *bundleVersions) Installed() (
	ids []domain.ExtensionID,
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
	id domain.ExtensionID,
) bool {
	_, err := os.Stat(filepath.Join(v.idDir(id), pointerName))
	return err == nil
}

func installedID(
	entry os.DirEntry,
) (
	id domain.ExtensionID,
	named bool,
) {
	if !entry.IsDir() || !usableSegment(entry.Name()) {
		return "", false
	}
	id, err := domain.NewExtensionID(entry.Name())
	return id, err == nil
}
