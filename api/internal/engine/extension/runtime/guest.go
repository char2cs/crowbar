package runtime

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

type guest struct {
	inner   *wacogo.Instance
	budget  *wacogo.Budget
	limits  Limits
	account *wacogo.MemoryAccount
}

func (g *guest) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	err = g.budget.Run(ctx, g.limits, func(callCtx context.Context) (callErr error) {
		results, callErr = g.inner.Call(callCtx, export, args...)
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (g *guest) Usage() (usage Usage) {
	return Usage{Held: g.inner.Held(), Memory: g.account.Used()}
}

func (g *guest) Close(ctx context.Context) (err error) {
	err = g.inner.Close(ctx)
	g.account.Close()
	return err
}
