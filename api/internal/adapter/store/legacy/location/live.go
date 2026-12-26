package location

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func Live(
	h home.Home,
) (
	bool,
	error,
) {
	present, err := Present(h)
	if err != nil || present {
		return present, err
	}
	_, err = os.Stat(Target(h, SpaceFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migration: %s: %w", SpaceFile, err)
	}
	return true, nil
}

func Present(
	h home.Home,
) (
	bool,
	error,
) {
	_, err := os.Stat(filepath.Join(h.State(), ViewFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migration: %s: %w", ViewFile, err)
	}
	return true, nil
}
