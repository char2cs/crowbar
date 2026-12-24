package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
)

type disk interface {
	io.WriteCloser
	Sync() error
}

type Ledger struct {
	records []Record
	file    disk
	broken  error
}

func Open(
	path string,
) (
	*Ledger,
	error,
) {
	img, err := load(path)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, durable.PrivateDirMode); err != nil {
		return nil, fmt.Errorf("migrate: ledger: create %s: %w", dir, err)
	}
	if img.size > img.intact {
		if err := os.Truncate(path, img.intact); err != nil {
			return nil, fmt.Errorf("migrate: ledger: drop torn tail of %s: %w", path, err)
		}
	}
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_APPEND|os.O_CREATE, durable.PrivateFileMode)
	if err != nil {
		return nil, fmt.Errorf("migrate: ledger: open %s: %w", path, err)
	}
	if img.absent {
		if err := durable.SyncDir(dir); err != nil {
			return nil, errors.Join(err, file.Close())
		}
	}
	return &Ledger{records: img.records, file: file}, nil
}

func (l *Ledger) Records() []Record {
	return l.records
}

func (l *Ledger) Append(
	r Record,
) error {
	if l.broken != nil {
		return l.broken
	}
	if r.Kind == "" {
		return errors.New("migrate: ledger: append: record has no kind")
	}
	r = r.Detached()
	r.V = recordVersion
	line, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("migrate: ledger: encode %s record: %w", r.Kind, err)
	}
	if _, err := l.file.Write(append(line, '\n')); err != nil {
		return l.poison("append", r.Kind, err)
	}
	if err := l.force(r.Kind); err != nil {
		return err
	}
	l.records = append(l.records, r)
	return nil
}

func (l *Ledger) force(
	kind string,
) error {
	if kind == KindCheckpoint {
		return nil
	}
	if err := l.file.Sync(); err != nil {
		return l.poison("sync", kind, err)
	}
	return nil
}

func (l *Ledger) poison(
	op string,
	kind string,
	err error,
) error {
	l.broken = fmt.Errorf("migrate: ledger: %s %s record: %w", op, kind, err)
	return l.broken
}

func (l *Ledger) Close() error {
	if err := l.file.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
		return fmt.Errorf("migrate: ledger: close: %w", err)
	}
	return nil
}
