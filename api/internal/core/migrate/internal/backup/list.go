package backup

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/archive"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/hometree"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
)

func List(
	h home.Home,
) (
	out []string,
	err error,
) {
	dir := dirOf(h)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("migrate: backup: list %s: %w", dir, err)
	}
	for _, entry := range entries {
		runID := strings.TrimSuffix(entry.Name(), archive.Ext)
		if _, err := time.Parse(outcome.IDLayout, runID); err != nil || entry.IsDir() == (runID != entry.Name()) {
			continue
		}
		out = append(out, entry.Name())
	}
	slices.SortFunc(out, func(
		a string,
		b string,
	) int {
		return strings.Compare(strings.TrimSuffix(a, archive.Ext), strings.TrimSuffix(b, archive.Ext))
	})
	for i, name := range out {
		out[i] = filepath.Join(dir, name)
	}
	return out, nil
}

func Prune(
	h home.Home,
	log *slog.Logger,
) error {
	backups, err := List(h)
	if err != nil || len(backups) < 2 {
		return err
	}
	var failures []error
	for _, path := range backups[:len(backups)-1] {
		size := hometree.Size(path)
		if err := RemoveTree(path); err != nil {
			failures = append(failures, err)
			continue
		}
		log.Info("migrate: deleted a backup a newer one superseded", "backup", path, "bytes", size,
			"kept", backups[len(backups)-1])
	}
	return errors.Join(failures...)
}

func CleanPartial(
	h home.Home,
) error {
	dir := dirOf(h)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("migrate: backup: list %s: %w", dir, err)
	}
	var failures []error
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), partialSuffix) {
			failures = append(failures, RemoveTree(filepath.Join(dir, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func OnDisk(
	path string,
) bool {
	on, err := Exists(path)
	return err == nil && on
}

func Exists(
	path string,
) (
	bool,
	error,
) {
	if path == "" {
		return false, nil
	}
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migrate: backup: inspect %s: %w", path, err)
	}
	return true, nil
}

func dirOf(
	h home.Home,
) string {
	return filepath.Join(h.MigrateDir(), dirName)
}
