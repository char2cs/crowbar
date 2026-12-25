package fake

import (
	"errors"
	"io/fs"
	"os"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type Owned []string

func OwnedWorktrees(paths ...string) Owned {
	return paths
}

func (o Owned) Created() (
	owned []string,
	err error,
) {
	return o, nil
}

func (o Owned) Stored(string) (
	owned []string,
	err error,
) {
	return o, nil
}

type DiskPaths struct {
	Granted []string
}

func (d DiskPaths) Exists(path string) (
	exists bool,
	err error,
) {
	if err = d.refusal(path); err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (d DiskPaths) Linked(path string) (
	linked bool,
	err error,
) {
	if err = d.refusal(path); err != nil {
		return false, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.Mode()&fs.ModeSymlink != 0, nil
}

func (d DiskPaths) refusal(path string) error {
	if d.Granted == nil {
		return nil
	}
	allowed := slices.ContainsFunc(d.Granted, func(granted string) bool {
		_, err := os.Stat(granted)
		return err == nil && owner.Inside(granted, path)
	})
	if allowed {
		return nil
	}
	return problem.Refused("path is outside the allowed roots: " + path)
}
