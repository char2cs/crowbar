package orphan

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan/internal/identity"
)

const (
	recordDirMode  = 0o700
	recordFileMode = 0o600
	recordSuffix   = ".json"
)

type records struct {
	dir string
}

func (s *records) Add(
	pid int,
) (
	err error,
) {
	rec, alive, err := identity.Capture(pid)
	if err != nil {
		return fmt.Errorf("orphan: capture group %d: %w", pid, err)
	}
	if !alive {
		return nil
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("orphan: encode record for %s: %w", rec, err)
	}
	err = os.WriteFile(s.path(rec.Group), data, recordFileMode)
	if err != nil {
		return fmt.Errorf("orphan: write record for %s: %w", rec, err)
	}
	return nil
}

func (s *records) Remove(
	group int,
) (
	err error,
) {
	err = os.Remove(s.path(group))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("orphan: remove record for group %d: %w", group, err)
	}
	return nil
}

func (s *records) load() (
	records []identity.Process,
	err error,
) {
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return nil, fmt.Errorf("orphan: open records in %q: %w", s.dir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("orphan: list records in %q: %w", s.dir, err)
	}
	var failures []error
	for _, entry := range entries {
		rec, ok := readRecord(root, entry.Name())
		if ok {
			records = append(records, rec)
			continue
		}
		failures = append(failures, root.Remove(entry.Name()))
	}
	return records, errors.Join(failures...)
}

func readRecord(
	root *os.Root,
	name string,
) (
	rec identity.Process,
	ok bool,
) {
	data, err := root.ReadFile(name)
	if err != nil {
		return identity.Process{}, false
	}
	err = json.Unmarshal(data, &rec)
	named := strings.TrimSuffix(name, recordSuffix) == strconv.Itoa(rec.Group)
	return rec, err == nil && rec.Valid() && named
}

func (s *records) path(
	group int,
) (
	path string,
) {
	return filepath.Join(s.dir, strconv.Itoa(group)+recordSuffix)
}

func openRecords(
	dir string,
) (
	opened *records,
	err error,
) {
	err = os.MkdirAll(dir, recordDirMode)
	if err != nil {
		return nil, fmt.Errorf("orphan: create record directory %q: %w", dir, err)
	}
	return &records{dir: dir}, nil
}

func NewStore(
	dir string,
) (
	store Store,
	err error,
) {
	opened, err := openRecords(dir)
	if err != nil {
		return nil, err
	}
	return opened, nil
}
