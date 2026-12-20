package unpack

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

type Compiler interface {
	Compile(ctx context.Context, wasm []byte) (loader.Module, error)
}
