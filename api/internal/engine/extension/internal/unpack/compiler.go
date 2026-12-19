package unpack

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Compiler interface {
	Compile(ctx context.Context, wasm []byte) (runtime.Module, error)
}
