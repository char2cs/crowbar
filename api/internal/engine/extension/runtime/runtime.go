package runtime

import (
	"context"
)

type Runtime interface {
	Compile(ctx context.Context, wasm []byte) (Module, error)
	Instantiate(ctx context.Context, m Module, imports Host) (Instance, error)
}
