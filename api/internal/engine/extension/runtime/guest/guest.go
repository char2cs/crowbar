package guest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

type guest struct {
	inner   instance.Instance
	budget  budget.Runner
	limits  budget.Limits
	account memory.Account
}

func New(
	inner instance.Instance,
	meter budget.Runner,
	limits budget.Limits,
	account memory.Account,
) (
	built Instance,
) {
	return &guest{inner: inner, budget: meter, limits: limits, account: account}
}

func (instance *guest) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	err = instance.budget.Run(ctx, instance.limits, func(callCtx context.Context) (callErr error) {
		results, callErr = instance.inner.Call(callCtx, export, args...)
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (instance *guest) Usage() (usage Usage) {
	return Usage{Held: instance.inner.Held(), Memory: instance.account.Used()}
}

func (instance *guest) Close(ctx context.Context) (err error) {
	err = instance.inner.Close(ctx)
	instance.account.Close()
	return err
}
