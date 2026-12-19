package place

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

func Live(
	h home.Home,
) (
	bool,
	error,
) {
	present, err := viewdb.Present(h)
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
