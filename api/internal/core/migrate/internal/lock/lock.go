package lock

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
)

var ErrHomeLocked = errors.New("migrate: another crowbar instance is using this home")

func Lock(
	h home.Home,
) (
	*Held,
	error,
) {
	if err := os.MkdirAll(h.State(), durable.PrivateDirMode); err != nil {
		return nil, fmt.Errorf("migrate: create state directory: %w", err)
	}
	return acquire(h, os.O_CREATE|os.O_RDWR)
}

func Probe(
	h home.Home,
) bool {
	held, err := acquire(h, os.O_RDWR)
	if errors.Is(err, ErrHomeLocked) {
		return true
	}
	if err != nil {
		return false
	}
	if err := held.Close(); err != nil {
		slog.Warn("migrate: probe home lock", "home", h.Root(), "err", err)
	}
	return false
}

func acquire(
	h home.Home,
	flag int,
) (
	*Held,
	error,
) {
	path := h.LockFile()
	file, err := os.OpenFile(filepath.Clean(path), flag, durable.PrivateFileMode)
	if err != nil {
		return nil, fmt.Errorf("migrate: open lock file %q: %w", path, err)
	}
	if err := lockFile(file); err != nil {
		return nil, errors.Join(fault(h, err), file.Close())
	}
	return &Held{file: file}, nil
}

func fault(
	h home.Home,
	err error,
) error {
	if errors.Is(err, ErrHomeLocked) {
		return fmt.Errorf("%w: %s", ErrHomeLocked, h.Root())
	}
	return fmt.Errorf("migrate: lock home %s: %w", h.Root(), err)
}
