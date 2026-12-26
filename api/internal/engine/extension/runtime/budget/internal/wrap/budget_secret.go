package wrap

import (
	"context"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witsecret "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/secret"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetSecret struct {
	witsecret.Host
	budget block.Suspender
}

func (secret budgetSecret) Get(
	ctx context.Context,
	name string,
) (
	result witabi.Result[*string, wittypes.Error],
	err error,
) {
	defer secret.budget.Suspend(block.SecretGet)()
	return secret.Host.Get(ctx, name)
}

func (secret budgetSecret) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	defer secret.budget.Suspend(block.SecretSet)()
	return secret.Host.Set(ctx, name, value)
}
