package wrap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetSecret struct {
	wit.Secret
	budget block.Suspender
}

func (secret budgetSecret) Get(
	ctx context.Context,
	name string,
) (
	result wit.Result[*string, wit.Error],
	err error,
) {
	defer secret.budget.Suspend(block.SecretGet)()
	return secret.Secret.Get(ctx, name)
}

func (secret budgetSecret) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	defer secret.budget.Suspend(block.SecretSet)()
	return secret.Secret.Set(ctx, name, value)
}
