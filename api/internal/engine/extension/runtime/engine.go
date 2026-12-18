package runtime

import (
	"github.com/partite-ai/wacogo"
	"github.com/tetratelabs/wazero"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/compilecache"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

type Engine struct {
	config Config
	engine *wacogo.Engine
	loader *loader.Loader
	cache  compilecache.Cache
	memory memory.Budget
	native wazero.CompilationCache
}
