package internal

import (
	"errors"
	"io/fs"
	"os"
)

type osPaths struct {
	stat func(string) (fs.FileInfo, error)
}

func newOSPaths() osPaths {
	return osPaths{stat: os.Stat}
}

func (p osPaths) Exists(
	path string,
) (
	bool,
	error,
) {
	_, err := p.stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (p osPaths) Stat(
	name string,
) (
	fs.FileInfo,
	error,
) {
	return p.stat(name)
}
