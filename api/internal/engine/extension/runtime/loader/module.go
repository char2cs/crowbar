package loader

import (
	"context"

	"github.com/partite-ai/wacogo"
)

type Module interface {
	Instantiate(
		ctx context.Context,
		options ...wacogo.InstantiateOption,
	) (
		component *wacogo.ComponentInstance,
		err error,
	)
	Close(ctx context.Context) (err error)
}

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
