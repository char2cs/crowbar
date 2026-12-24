package file

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

var (
	ErrWatchLimit           = watch.ErrWatchLimit
	ErrPathEscapesWorkspace = safepath.ErrPathEscapesWorkspace
	ErrNotAbsolute          = safepath.ErrNotAbsolute
	ErrDanglingSymlink      = safepath.ErrDanglingSymlink
	ErrFileTooLarge         = safepath.ErrFileTooLarge
	ErrDocumentChanged      = safepath.ErrDocumentChanged
)

func DefaultExcludeNames() []string {
	return ignore.ExcludedNames()
}

func Canonical(
	path string,
) string {
	return safepath.Canonical(path)
}

func Locate(
	path string,
	roots []string,
) (
	hits []int,
	rel string,
) {
	return safepath.Locate(path, roots)
}
