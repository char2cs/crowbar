package instance

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

type runtimeOpener struct {
	runtime Runtime
	module  loader.Module
	imports wit.Imports
	limits  guest.Limits
}

func NewRuntimeOpener(
	engine Runtime,
	module loader.Module,
	imports wit.Imports,
	limits guest.Limits,
) Opener {
	return &runtimeOpener{runtime: engine, module: module, imports: imports, limits: limits}
}

func (o *runtimeOpener) Open(
	ctx context.Context,
) (
	instance Instance,
	err error,
) {
	return o.runtime.Instantiate(ctx, o.module, o.imports, o.limits)
}

func (o *runtimeOpener) Close(
	ctx context.Context,
) error {
	return o.module.Close(ctx)
}
