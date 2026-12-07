package runtime

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

type Runtime interface {
	Compile(ctx context.Context, wasm []byte) (Module, error)
	Instantiate(ctx context.Context, m Module, imports Host) (Instance, error)
}

func AllowedWASIImports() (names []string) {
	return wacogo.AllowedWASIImports()
}
