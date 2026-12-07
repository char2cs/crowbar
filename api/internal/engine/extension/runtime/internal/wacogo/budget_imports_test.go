package wacogo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const wrappedCallDuration = time.Hour

type wrappedCase struct {
	name    string
	call    string
	charged bool
}

func runWrapped(
	t *testing.T,
	clock *manualClock,
	imports Imports,
	invoke func(ctx context.Context, wrapped Imports) error,
) (
	charged bool,
) {
	t.Helper()
	budget := NewBudget(clock)
	wrapped := budget.Wrap(imports)
	err := budget.Run(
		t.Context(),
		BudgetLimits{CPU: time.Second},
		func(ctx context.Context) error {
			return invokeThenCheck(ctx, wrapped, invoke)
		},
	)
	return errors.Is(err, ErrCpuBudget)
}

func invokeThenCheck(
	ctx context.Context,
	wrapped Imports,
	invoke func(ctx context.Context, wrapped Imports) error,
) (
	err error,
) {
	if err = invoke(ctx, wrapped); err != nil {
		return err
	}
	return ctx.Err()
}

func TestBudgetWrapKeepsAbsentImportsAbsent(t *testing.T) {
	budget := NewBudget(newManualClock())
	wrapped := budget.Wrap(Imports{})
	require.Nil(t, wrapped.Process)
	require.Nil(t, wrapped.Net)
	require.Nil(t, wrapped.Secret)
	require.Nil(t, wrapped.Fs)
}
