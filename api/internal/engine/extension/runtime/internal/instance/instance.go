package instance

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const instantiateAction = "instantiate"

type Instance interface {
	Call(
		ctx context.Context,
		export string,
		args ...any,
	) (
		results []any,
		err error,
	)
	Held() (held bool)
	Close(ctx context.Context) (err error)
}

func New(
	ctx context.Context,
	linker loader.Linker,
	module loader.Module,
	imports wit.Imports,
	account memory.Account,
) (
	instance Instance,
	err error,
) {
	if err = check.Provided(imports); err != nil {
		return nil, err
	}
	owner := owned.New()
	built := &running{imports: owner.Wrap(imports), handles: owner}
	ctx = scope.With(ctx, built.imports)
	err = crash.Guard(instantiateAction, func() error {
		return built.assemble(ctx, linker, module, account)
	})
	if err != nil {
		return nil, errors.Join(err, built.Close(ctx))
	}
	return built, nil
}
