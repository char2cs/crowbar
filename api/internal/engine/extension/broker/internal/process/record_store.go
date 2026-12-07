package process

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	recordDirMode  = 0o700
	recordFileMode = 0o600
	recordSuffix   = ".json"
)

type recordStore struct {
	dir string
}

func newRecordStore(
	dir string,
) (
	store *recordStore,
	err error,
) {
	err = os.MkdirAll(dir, recordDirMode)
	if err != nil {
		return nil, fmt.Errorf("process: create record directory %q: %w", dir, err)
	}
	return &recordStore{dir: dir}, nil
}

func (s *recordStore) add(
	pid int,
) (
	err error,
) {
	rec, alive, err := capture(pid)
	if err != nil {
		return fmt.Errorf("process: capture group %d: %w", pid, err)
	}
	if !alive {
		return nil
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("process: encode record for %s: %w", rec, err)
	}
	err = os.WriteFile(s.path(rec.Group), data, recordFileMode)
	if err != nil {
		return fmt.Errorf("process: write record for %s: %w", rec, err)
	}
	return nil
}

func (s *recordStore) remove(
	group int,
) (
	err error,
) {
	err = os.Remove(s.path(group))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("process: remove record for group %d: %w", group, err)
	}
	return nil
}

func (s *recordStore) load() (
	records []record,
	err error,
) {
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return nil, fmt.Errorf("process: open records in %q: %w", s.dir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("process: list records in %q: %w", s.dir, err)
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
	rec record,
	ok bool,
) {
	data, err := root.ReadFile(name)
	if err != nil {
		return record{}, false
	}
	err = json.Unmarshal(data, &rec)
	named := strings.TrimSuffix(name, recordSuffix) == strconv.Itoa(rec.Group)
	return rec, err == nil && rec.valid() && named
}

func (s *recordStore) path(
	group int,
) (
	path string,
) {
	return filepath.Join(s.dir, strconv.Itoa(group)+recordSuffix)
}
