package instance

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
		limits guest.Limits,
	) (
		instance guest.Instance,
		err error,
	)
}
