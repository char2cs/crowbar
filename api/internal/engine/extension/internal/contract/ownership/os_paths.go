package ownership

import (
	"os"
	"path/filepath"
)

type OSPaths struct {
	evalSymlinks func(string) (string, error)
	stat         func(string) (os.FileInfo, error)
}

func NewOSPaths() *OSPaths {
	return &OSPaths{evalSymlinks: filepath.EvalSymlinks, stat: os.Stat}
}

func (p *OSPaths) EvalSymlinks(
	path string,
) (
	resolved string,
	err error,
) {
	return p.evalSymlinks(path)
}

func (p *OSPaths) Exists(
	path string,
) bool {
	_, err := p.stat(path)
	return err == nil
}
