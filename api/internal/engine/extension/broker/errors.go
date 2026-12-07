package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
)

var (
	ErrProcessNotAbsolute  = process.ErrNotAbsolute
	ErrProcessOutsideRoots = process.ErrOutsideRoots
	ErrProgramNotFound     = process.ErrProgramNotFound
	ErrNotAbsolute         = fs.ErrNotAbsolute
	ErrOutsideRoots        = fs.ErrOutsideRoots
	ErrRootRefused         = fs.ErrRootRefused
	ErrDenied              = fs.ErrDenied
	ErrCrossRoot           = fs.ErrCrossRoot
	ErrRootItself          = fs.ErrRootItself
	ErrInvalidRange        = fs.ErrInvalidRange
	ErrReadTooLarge        = fs.ErrReadTooLarge
	ErrInvalidDepth        = fs.ErrInvalidDepth
	ErrNoKeychain          = secret.ErrNoKeychain
	ErrMissing             = secret.ErrMissing
)
