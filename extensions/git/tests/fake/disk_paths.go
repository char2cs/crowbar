package fake

import (
	"errors"
	"io/fs"
	"os"
)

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
