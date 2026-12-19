package viewdb

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func Present(
	h home.Home,
) (
	bool,
	error,
) {
	_, err := os.Stat(filepath.Join(h.State(), File))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migration: %s: %w", File, err)
	}
	return true, nil
}
