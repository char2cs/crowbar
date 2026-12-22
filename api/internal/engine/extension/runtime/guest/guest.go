package guest

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

type guest struct {
	inner   instance.Instance
	budget  budget.Runner
	limits  budget.Limits
	cpu     map[string]time.Duration
	account memory.Account
}

func New(
	inner instance.Instance,
	meter budget.Runner,
	limits budget.Limits,
	cpu map[string]time.Duration,
	account memory.Account,
) (
	built Instance,
) {
	return &guest{inner: inner, budget: meter, limits: limits, cpu: cpu, account: account}
}

func (wrapped *guest) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	err = wrapped.budget.Run(ctx, wrapped.limitsOf(export), func(callCtx context.Context) (callErr error) {
		results, callErr = wrapped.inner.Call(callCtx, export, args...)
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (wrapped *guest) limitsOf(export string) (limits budget.Limits) {
	limits = wrapped.limits
	if declared := wrapped.cpu[export]; declared > 0 {
		limits.CPU = declared
		return limits
	}
	if perExport, found := limits.PerExport[export]; found {
		limits.CPU = perExport
	}
	return limits
}

func (wrapped *guest) Usage() (usage Usage) {
	return Usage{Held: wrapped.inner.Held(), Memory: wrapped.account.Used()}
}

func (wrapped *guest) Close(ctx context.Context) (err error) {
	err = wrapped.inner.Close(ctx)
	wrapped.account.Close()
	return err
}
