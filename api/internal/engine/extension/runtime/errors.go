package runtime

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

var (
	ErrMemoryUnavailable = wacogo.ErrMemoryUnavailable
	ErrImportNotAllowed  = wacogo.ErrImportNotAllowed
	ErrUnknownExport     = wacogo.ErrUnknownExport
	ErrArgument          = wacogo.ErrArgument
	ErrCPUBudget         = wacogo.ErrCpuBudget
	ErrWallClock         = wacogo.ErrWallClock
)
