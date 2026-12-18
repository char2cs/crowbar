package loader

import (
	"context"
	"io"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
)

type Compiler interface {
	Compile(
		ctx context.Context,
		wasm []byte,
	) (
		module Module,
		err error,
	)
	Close(ctx context.Context) (err error)
}

type Linker interface {
	Caller(ctx context.Context) (
		caller *host.ComponentInstance,
		err error,
	)
	Open(ctx context.Context) (
		hosts Hosts,
		err error,
	)
}

type Loader interface {
	Compiler
	Linker
}

func New(
	ctx context.Context,
	engine *wacogo.Engine,
	log io.Writer,
) (
	loader Loader,
	err error,
) {
	return newLinker(ctx, engine, log)
}
