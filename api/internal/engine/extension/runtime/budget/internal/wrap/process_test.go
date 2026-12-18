package wrap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type clockedProcess struct {
	wit.Process
	clock *manualClock
}

func (process clockedProcess) Run(
	_ context.Context,
	_ wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	process.clock.Advance(wrappedCallDuration)
	result.Ok = clockedChild{clock: process.clock}
	return result, nil
}

type failingProcess struct {
	wit.Process
}

func (failingProcess) Run(
	_ context.Context,
	_ wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	result.Failed = true
	return result, nil
}

func TestBudgetProcessRunIsBlocking(t *testing.T) {
	clock := newManualClock()
	charged := runWrapped(
		t,
		clock,
		wit.Imports{Process: clockedProcess{clock: clock}},
		func(
			ctx context.Context,
			wrapped wit.Imports,
		) error {
			_, err := wrapped.Process.Run(ctx, wit.ProcessCommand{})
			return err
		},
	)
	require.False(t, charged)
}

func TestBudgetProcessRunFailureHasNoChild(t *testing.T) {
	metered := budget.New(newManualClock())
	wrapped := metered.Wrap(wit.Imports{Process: failingProcess{}})
	started, err := wrapped.Process.Run(t.Context(), wit.ProcessCommand{})
	require.NoError(t, err)
	require.True(t, started.Failed)
	require.Nil(t, started.Ok)
}
