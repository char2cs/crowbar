package runtime

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

const (
	GlobalMemoryBudget    = wacogo.GlobalMemoryBudget
	DefaultInstanceMemory = wacogo.DefaultInstanceMemory
)

type Config struct {
	CacheDir       string
	Version        string
	MemoryBudget   uint64
	InstanceMemory uint64
	Limits         Limits
	Clock          Clock
	Log            io.Writer
}
