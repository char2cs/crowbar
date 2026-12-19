package file

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/failure"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

var (
	ErrWatchLimit           = failure.ErrWatchLimit
	ErrPathEscapesWorkspace = safepath.ErrPathEscapesWorkspace
	ErrNotAbsolute          = safepath.ErrNotAbsolute
	ErrDanglingSymlink      = safepath.ErrDanglingSymlink
	ErrFileTooLarge         = safepath.ErrFileTooLarge
)
