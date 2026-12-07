package wacogo

import "context"

type budgetSecret struct {
	Secret
	budget *Budget
}

func (secret budgetSecret) Get(
	ctx context.Context,
	name string,
) (
	result Result[*string, Error],
	err error,
) {
	defer secret.budget.Suspend(importSecretGet)()
	return secret.Secret.Get(ctx, name)
}

func (secret budgetSecret) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result Result[Unit, Error],
	err error,
) {
	defer secret.budget.Suspend(importSecretSet)()
	return secret.Secret.Set(ctx, name, value)
}
