package pool

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type RuntimeOpener struct {
	runtime runtime.Runtime
	module  loader.Module
	imports wit.Imports
}

func NewRuntimeOpener(
	engine runtime.Runtime,
	module loader.Module,
	imports wit.Imports,
) *RuntimeOpener {
	return &RuntimeOpener{runtime: engine, module: module, imports: imports}
}

func (o *RuntimeOpener) Open(
	ctx context.Context,
) (
	instance Instance,
	err error,
) {
	return o.runtime.Instantiate(ctx, o.module, o.imports)
}
