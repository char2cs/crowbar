package process

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	minGroup   = 2
	stampLabel = "%d.%06d"
)

type record struct {
	Group int    `json:"group"`
	Start string `json:"start"`
	Boot  string `json:"boot"`
}

func capture(
	pid int,
) (
	rec record,
	alive bool,
	err error,
) {
	start, alive, err := startTime(pid)
	if err != nil || !alive {
		return record{}, false, err
	}
	boot, err := bootID()
	if err != nil {
		return record{}, false, err
	}
	return record{Group: pid, Start: start, Boot: boot}, true, nil
}

func (r record) valid() (ok bool) {
	return r.Group >= minGroup && r.Start != "" && r.Boot != ""
}

func (r record) owned(
	boot string,
) (
	owned bool,
) {
	start, alive, err := startTime(r.Group)
	if err != nil || !alive {
		return false
	}
	return r.Boot == boot && r.Start == start
}

func (r record) replaced() (replaced bool) {
	start, alive, err := startTime(r.Group)
	if err != nil {
		return true
	}
	return alive && r.Start != start
}

func (r record) String() (text string) {
	return fmt.Sprintf("group %d", r.Group)
}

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

type Sweeper struct {
	store *recordStore
	grace time.Duration
	log   *slog.Logger
}

func NewSweeper(
	dir string,
	grace time.Duration,
	log *slog.Logger,
) (
	sweeper *Sweeper,
	err error,
) {
	store, err := newRecordStore(dir)
	if err != nil {
		return nil, err
	}
	return &Sweeper{store: store, grace: grace, log: log}, nil
}

func (s *Sweeper) Sweep(
	ctx context.Context,
) (
	err error,
) {
	records, loadErr := s.store.load()
	boot, err := bootID()
	if err != nil {
		return errors.Join(loadErr, err)
	}
	targets := s.terminate(records, boot)
	waitErr := s.wait(ctx, targets)
	s.kill(targets)
	return errors.Join(loadErr, waitErr)
}

func (s *Sweeper) terminate(
	records []record,
	boot string,
) (
	targets []record,
) {
	for _, rec := range records {
		if !rec.owned(boot) {
			s.forget(rec)
			continue
		}
		s.signal(rec, syscall.SIGTERM)
		targets = append(targets, rec)
	}
	return targets
}

func (s *Sweeper) wait(
	ctx context.Context,
	targets []record,
) (
	err error,
) {
	if len(targets) == 0 {
		return nil
	}
	timer := time.NewTimer(s.grace)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("process: sweep: %w", ctx.Err())
	}
}

func (s *Sweeper) kill(
	targets []record,
) {
	for _, rec := range targets {
		if !rec.replaced() {
			s.signal(rec, syscall.SIGKILL)
		}
		s.forget(rec)
	}
}

func (s *Sweeper) forget(
	rec record,
) {
	err := s.store.remove(rec.Group)
	if err != nil {
		s.log.Warn("process: sweep record", slog.Any("err", err))
	}
}

func (s *Sweeper) signal(
	rec record,
	signal syscall.Signal,
) {
	err := signalGroup(rec.Group, signal)
	if err != nil {
		s.log.Warn("process: sweep signal", slog.Int("group", rec.Group), slog.String("signal", signal.String()), slog.Any("err", err))
	}
}

func signalGroup(
	group int,
	signal syscall.Signal,
) (
	err error,
) {
	err = syscall.Kill(-group, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("process: signal group %d: %w", group, err)
	}
	return nil
}
