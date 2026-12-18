package ownership

import (
	"os"
	"path/filepath"
)

type OSPaths interface {
	EvalSymlinks(
		path string,
	) (
		resolved string,
		err error,
	)
	Exists(
		path string,
	) bool
}
type osPaths struct {
	evalSymlinks func(string) (string, error)
	stat         func(string) (os.FileInfo, error)
}

func NewOSPaths() *osPaths {
	return &osPaths{evalSymlinks: filepath.EvalSymlinks, stat: os.Stat}
}

func (p *osPaths) EvalSymlinks(
	path string,
) (
	resolved string,
	err error,
) {
	return p.evalSymlinks(path)
}

func (p *osPaths) Exists(
	path string,
) bool {
	_, err := p.stat(path)
	return err == nil
}
