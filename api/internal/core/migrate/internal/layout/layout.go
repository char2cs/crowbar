package layout

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
)

var errUnreadable = errors.New("migrate: LAYOUT file is unreadable")

func isLayoutNumber(
	text string,
) bool {
	notDigit := func(r rune) bool { return r < '0' || r > '9' }
	return text != "" && strings.IndexFunc(text, notDigit) < 0
}

func Read(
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
		return 0, fmt.Errorf("%w: %s: %w", errUnreadable, path, err)
	}
	text := strings.TrimSpace(string(raw))
	if !isLayoutNumber(text) {
		return 0, fmt.Errorf("%w: %s: not a non-negative integer", errUnreadable, path)
	}
	layout, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%w: %s: %w", errUnreadable, path, err)
	}
	return layout, nil
}

func Write(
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
	return durable.SyncDir(h.Root())
}

func stageLayout(
	path string,
	v int,
) error {
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, durable.PrivateFileMode)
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
