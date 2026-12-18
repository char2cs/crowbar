package runtime

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type Runtime interface {
	Compile(
		ctx context.Context,
		wasm []byte,
	) (
		module loader.Module,
		err error,
	)
	Instantiate(
		ctx context.Context,
		module loader.Module,
		imports wit.Imports,
	) (
		instance guest.Instance,
		err error,
	)
}

func New(
	ctx context.Context,
	config Config,
) (
	engine *Engine,
	err error,
) {
	engine, err = open(ctx, config)
	if err != nil {
		return nil, err
	}
	return engine, nil
}
