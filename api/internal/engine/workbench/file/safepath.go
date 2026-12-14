package file

import "github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"

var (
	ErrPathEscapesWorkspace = model.ErrPathEscapesWorkspace
	ErrNotAbsolute          = model.ErrNotAbsolute
	ErrDanglingSymlink      = model.ErrDanglingSymlink
	ErrFileTooLarge         = model.ErrFileTooLarge
)

func Canonical(path string) string {
	return model.Canonical(path)
}

func Locate(
	path string,
	roots []string,
) (
	hits []int,
	rel string,
) {
	return model.Locate(path, roots)
}
