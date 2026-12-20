package system

import (
	"errors"
	"io/fs"
	"os"
)

type Paths struct {
	stat func(string) (fs.FileInfo, error)
}

func NewPaths() Paths {
	return Paths{stat: os.Stat}
}

func (p Paths) Exists(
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

func (p Paths) Stat(
	name string,
) (
	fs.FileInfo,
	error,
) {
	return p.stat(name)
}
