package fake

import (
	"errors"
	"io/fs"
	"os"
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

type DiskPaths struct{}

func (DiskPaths) Exists(path string) (
	exists bool,
	err error,
) {
	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
