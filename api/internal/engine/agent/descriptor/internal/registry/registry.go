package registry

import (
	"io/fs"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
)

type registry struct {
	homeDir string
	files   fs.FS
	icons   *svgicon.Validator
}

func New(
	homeDir string,
	files fs.FS,
	icons *svgicon.Validator,
) *registry {
	return &registry{homeDir: homeDir, files: files, icons: icons}
}
