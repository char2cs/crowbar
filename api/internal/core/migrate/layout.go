package migrate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

var errLayoutUnreadable = errors.New("migrate: LAYOUT file is unreadable")

func isLayoutNumber(
	text string,
) bool {
	return text != "" && strings.IndexFunc(text, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

func readLayout(
	h home.Home,
) (
	int,
	error,
) {
	path := h.LayoutFile()
	raw, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("%w: %s: %w", errLayoutUnreadable, path, err)
	}
	text := strings.TrimSpace(string(raw))
	if !isLayoutNumber(text) {
		return 0, fmt.Errorf("%w: %s: not a non-negative integer", errLayoutUnreadable, path)
	}
	layout, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%w: %s: %w", errLayoutUnreadable, path, err)
	}
	return layout, nil
}

func writeLayout(
	h home.Home,
	v int,
) error {
	if v < 0 {
		return fmt.Errorf("migrate: write LAYOUT: negative layout %d", v)
	}
	path := h.LayoutFile()
	tmp := path + ".tmp"
	if err := stageLayout(tmp, v); err != nil {
		return errors.Join(err, removeStaged(tmp))
	}
	if err := os.Rename(tmp, path); err != nil {
		return errors.Join(fmt.Errorf("migrate: write LAYOUT: commit: %w", err), removeStaged(tmp))
	}
	return syncDir(h.Root())
}

func stageLayout(
	path string,
	v int,
) error {
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, privateFileMode)
	if err != nil {
		return fmt.Errorf("migrate: write layout: create %s: %w", path, err)
	}
	if _, err := file.WriteString(strconv.Itoa(v) + "\n"); err != nil {
		return errors.Join(fmt.Errorf("migrate: write layout: write %s: %w", path, err), file.Close())
	}
	if err := file.Sync(); err != nil {
		return errors.Join(fmt.Errorf("migrate: write layout: sync %s: %w", path, err), file.Close())
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("migrate: write layout: close %s: %w", path, err)
	}
	return nil
}

func removeStaged(
	path string,
) error {
	err := os.Remove(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("migrate: remove %s: %w", path, err)
}

func syncDir(
	dir string,
) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	handle, err := os.Open(filepath.Clean(dir))
	if err != nil {
		return fmt.Errorf("migrate: sync %s: %w", dir, err)
	}
	if err := handle.Sync(); err != nil {
		return errors.Join(fmt.Errorf("migrate: sync %s: %w", dir, err), handle.Close())
	}
	if err := handle.Close(); err != nil {
		return fmt.Errorf("migrate: sync %s: close: %w", dir, err)
	}
	return nil
}
