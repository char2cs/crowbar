package pool

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type RuntimeOpener struct {
	runtime runtime.Runtime
	module  runtime.Module
	imports runtime.Host
}

func NewRuntimeOpener(
	engine runtime.Runtime,
	module runtime.Module,
	imports runtime.Host,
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
