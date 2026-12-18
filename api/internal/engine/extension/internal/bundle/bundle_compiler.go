package bundle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

type bundleCompiler interface {
	Compile(ctx context.Context, wasm []byte) (loader.Module, error)
}
