package handoffscan

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const viewedFile = "review-viewed.json"

func ShellDir(
	h home.Home,
) (
	dir string,
) {
	return filepath.Join(h.Root(), "shell")
}

func ReadHandoffViewed(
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

func ViewedRecords(
	owners handoffrecord.Owners,
	marks map[string]map[string]string,
) (
	records []handoffrecord.Record,
) {
	for workspaceID, files := range marks {
		key, ok := owners.Key(workspaceID)
		if !ok || len(files) == 0 {
			continue
		}
		records = append(records, handoffrecord.Record{
			Key:    handoffrecord.ReviewPrefix + key,
			Value:  files,
			Counts: migratetally.Counts{handoffrecord.Viewed: int64(len(files))},
		})
	}
	return records
}
