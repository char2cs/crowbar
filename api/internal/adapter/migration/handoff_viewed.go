package migration

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const viewedFile = "review-viewed.json"

func handoffShellDir(
	h home.Home,
) (
	dir string,
) {
	return filepath.Join(h.Root(), "shell")
}

func readHandoffViewed(
	dir string,
) (
	marks map[string]map[string]string,
	err error,
) {
	root, err := os.OpenRoot(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("handoff: open the shell directory: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	data, err := root.ReadFile(viewedFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("handoff: read viewed marks: %w", err)
	}
	if err = json.Unmarshal(data, &marks); err != nil {
		return nil, fmt.Errorf("handoff: viewed marks are not readable JSON: %w", err)
	}
	return marks, nil
}

func handoffViewedRecords(
	owners handoffOwners,
	marks map[string]map[string]string,
) (
	records []handoffRecord,
) {
	for workspaceID, files := range marks {
		key, ok := owners.key(workspaceID)
		if !ok || len(files) == 0 {
			continue
		}
		records = append(records, handoffRecord{
			Key:    handoffReviewPrefix + key,
			Value:  files,
			Counts: migrate.Counts{handoffViewed: int64(len(files))},
		})
	}
	return records
}
