package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Wasm interface {
	runtime.Runtime
	CacheEntries() (
		count int,
		err error,
	)
}
