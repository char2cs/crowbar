package instance

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type runtimeOpener struct {
	runtime runtime.Runtime
	module  runtime.Module
	imports runtime.Host
}

func NewRuntimeOpener(
	engine runtime.Runtime,
	module runtime.Module,
	imports runtime.Host,
) Opener {
	return &runtimeOpener{runtime: engine, module: module, imports: imports}
}

func (o *runtimeOpener) Open(
	ctx context.Context,
) (
	instance Instance,
	err error,
) {
	return o.runtime.Instantiate(ctx, o.module, o.imports)
}
