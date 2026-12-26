package ownership

import (
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
)

type osPaths struct {
	evalSymlinks func(string) (string, error)
	readlink     func(string) (string, error)
	stat         func(string) (os.FileInfo, error)
}

func NewPaths() folderport.FoldersPaths {
	return &osPaths{evalSymlinks: filepath.EvalSymlinks, readlink: os.Readlink, stat: os.Stat}
}

func (p *osPaths) EvalSymlinks(
	path string,
) (
	resolved string,
	err error,
) {
	return p.evalSymlinks(path)
}

func (p *osPaths) Readlink(
	path string,
) (
	target string,
	err error,
) {
	return p.readlink(path)
}

func (p *osPaths) Exists(
	path string,
) bool {
	_, err := p.stat(path)
	return err == nil
}
