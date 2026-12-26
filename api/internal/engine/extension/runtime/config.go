package runtime

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type Config struct {
	CacheDir       string
	Version        string
	MemoryBudget   uint64
	InstanceMemory uint64
	Limits         budget.Limits
	Clock          budget.Clock
	Log            io.Writer
}
