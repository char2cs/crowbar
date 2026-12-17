package migrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

var errLedgerCorrupt = errors.New("migrate: ledger is corrupt")

const (
	ledgerName    = "ledger.jsonl"
	recordVersion = 1

	kindRunStart   = "run.start"
	kindBackup     = "backup"
	kindStepStart  = "step.start"
	kindCheckpoint = "checkpoint"
	kindNote       = "note"
	kindStepDone   = "step.done"
	kindStepFail   = "step.fail"
	kindRunEnd     = "run.end"

	outcomeApplied     = "applied"
	outcomeCompleted   = "completed"
	outcomeFailed      = "failed"
	outcomeInterrupted = "interrupted"
)

func endsRun(
	id string,
) func(record) bool {
	return func(r record) bool {
		return r.Kind == kindRunEnd && r.Run == id
	}
}

func layoutOf(
	p *int,
) int {
	if p == nil {
		return 0
	}
	return *p
}

func loadLedger(
	path string,
) (
	img ledgerImage,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return ledgerImage{absent: true}, nil
	}
	if err != nil {
		return ledgerImage{}, fmt.Errorf("migrate: ledger: read %s: %w", path, err)
	}
	img = ledgerImage{size: int64(len(raw))}
	rest := raw
	for lineNo := 1; len(rest) > 0; lineNo++ {
		text, after, terminated := bytes.Cut(rest, []byte{'\n'})
		if !terminated {
			break
		}
		r, err := parseRecord(text)
		if err != nil {
			return ledgerImage{}, fmt.Errorf("%w: %s: line %d: %w", errLedgerCorrupt, path, lineNo, err)
		}
		img.view.records = append(img.view.records, r)
		img.intact += int64(len(text)) + 1
		rest = after
	}
	return img, nil
}

func parseRecord(
	text []byte,
) (
	r record,
	err error,
) {
	if err := json.Unmarshal(text, &r); err != nil {
		return record{}, err
	}
	if r.Kind == "" {
		return record{}, errors.New("record has no kind")
	}
	return r, nil
}

func readLedger(
	path string,
) (
	ledgerView,
	error,
) {
	img, err := loadLedger(path)
	return img.view, err
}

type ledger struct {
	view   ledgerView
	file   *os.File
	broken error
}

func openLedger(
	path string,
) (
	*ledger,
	error,
) {
	img, err := loadLedger(path)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, privateDirMode); err != nil {
		return nil, fmt.Errorf("migrate: ledger: create %s: %w", dir, err)
	}
	if img.size > img.intact {
		if err := os.Truncate(path, img.intact); err != nil {
			return nil, fmt.Errorf("migrate: ledger: drop torn tail of %s: %w", path, err)
		}
	}
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_APPEND|os.O_CREATE, privateFileMode)
	if err != nil {
		return nil, fmt.Errorf("migrate: ledger: open %s: %w", path, err)
	}
	if img.absent {
		if err := syncDir(dir); err != nil {
			return nil, errors.Join(err, file.Close())
		}
	}
	return &ledger{view: img.view, file: file}, nil
}

func (l *ledger) append(
	r record,
) error {
	if l.broken != nil {
		return l.broken
	}
	if r.Kind == "" {
		return errors.New("migrate: ledger: append: record has no kind")
	}
	r = r.detached()
	r.V = recordVersion
	line, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("migrate: ledger: encode %s record: %w", r.Kind, err)
	}
	if _, err := l.file.Write(append(line, '\n')); err != nil {
		return l.poison("append", r.Kind, err)
	}
	if err := l.file.Sync(); err != nil {
		return l.poison("sync", r.Kind, err)
	}
	l.view.records = append(l.view.records, r)
	return nil
}

func (l *ledger) poison(
	op string,
	kind string,
	err error,
) error {
	l.broken = fmt.Errorf("migrate: ledger: %s %s record: %w", op, kind, err)
	return l.broken
}

func (l *ledger) Close() error {
	if err := l.file.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
		return fmt.Errorf("migrate: ledger: close: %w", err)
	}
	return nil
}
