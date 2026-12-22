package backup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/archive"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/hometree"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

const (
	dirName       = "backups"
	partialSuffix = ".partial"
)

func State(
	h home.Home,
	runID string,
	layout int,
	extra []string,
	free disk.FreeBytesFunc,
) (
	Result,
	error,
) {
	if !singleSegment(runID) {
		return Result{}, fmt.Errorf("migrate: backup: run id %q is not a single path segment", runID)
	}
	stats, err := Measure(h, extra)
	if err != nil {
		return Result{}, err
	}
	if stats.Files == 0 {
		return Result{}, nil
	}
	final := backupPath(h, runID)
	if err := requireAbsent(final); err != nil {
		return Result{}, err
	}
	if _, err := Room(h.Root(), stats.Bytes, free); err != nil {
		return Result{}, err
	}
	return writeBackup(h, runID, layout, extra)
}

func backupPath(
	h home.Home,
	runID string,
) string {
	return filepath.Join(dirOf(h), runID+archive.Ext)
}

func singleSegment(
	runID string,
) bool {
	return runID != "." &&
		filepath.IsLocal(runID) &&
		!strings.ContainsAny(runID, `/\`) &&
		!strings.HasSuffix(runID, partialSuffix)
}

func writeBackup(
	h home.Home,
	runID string,
	layout int,
	extra []string,
) (
	Result,
	error,
) {
	backups := dirOf(h)
	final := backupPath(h, runID)
	partial := final + partialSuffix
	if err := os.MkdirAll(backups, durable.PrivateDirMode); err != nil {
		return Result{}, fmt.Errorf("migrate: backup: %w", err)
	}
	a, err := archive.Write(partial, func(a *archive.Writer) error { return fillBackup(h, a, layout, extra) })
	if err == nil {
		err = archive.Verify(partial, a.Sums())
	}
	if err != nil {
		return Result{}, errors.Join(fmt.Errorf("migrate: backup: %w", err), RemoveTree(partial))
	}
	if err := os.Rename(partial, final); err != nil {
		return Result{}, errors.Join(fmt.Errorf("migrate: backup: commit %s: %w", runID, err), RemoveTree(partial))
	}
	if err := syncDirs(backups, h.MigrateDir(), h.Root()); err != nil {
		return Result{}, errors.Join(fmt.Errorf("migrate: backup: make %s durable: %w", runID, err), RemoveTree(final))
	}
	info, err := os.Stat(final)
	if err != nil {
		return Result{}, fmt.Errorf("migrate: backup: %w", err)
	}
	return Result{Path: final, Bytes: a.Bytes(), Packed: info.Size()}, nil
}

func fillBackup(
	h home.Home,
	a *archive.Writer,
	layout int,
	extra []string,
) error {
	if err := a.AddTree(h.State(), filepath.Base(h.State()), hometree.IsHomeLock); err != nil {
		return err
	}
	if err := a.AddBytes(filepath.Base(h.LayoutFile()), []byte(strconv.Itoa(layout)+"\n")); err != nil {
		return err
	}
	ledgerFile := ledger.Path(h)
	info, err := os.Stat(ledgerFile)
	if err != nil {
		return fmt.Errorf("copy the ledger: %w", err)
	}
	if err := a.AddFile(homeRel(h, ledgerFile), ledgerFile, info); err != nil {
		return err
	}
	matches, err := extraMatches(h, extra)
	if err != nil {
		return err
	}
	for _, path := range matches {
		if err := a.AddTree(path, homeRel(h, path), hometree.NoSkip); err != nil {
			return err
		}
	}
	return nil
}

func homeRel(
	h home.Home,
	path string,
) string {
	rel, err := filepath.Rel(h.Root(), path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func RemoveTree(
	path string,
) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("migrate: backup: remove %s: %w", path, err)
	}
	return nil
}

func syncDirs(
	dirs ...string,
) error {
	for _, dir := range dirs {
		if err := durable.SyncDir(dir); err != nil {
			return err
		}
	}
	return nil
}

func requireAbsent(
	path string,
) error {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("migrate: backup: inspect %s: %w", path, err)
	}
	return fmt.Errorf("migrate: backup: %s already exists: %w", path, fs.ErrExist)
}
