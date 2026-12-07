package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type clockedProcess struct {
	Process
	clock *manualClock
}

func (process clockedProcess) Run(
	_ context.Context,
	_ ProcessCommand,
) (
	result Result[ProcessChild, Error],
	err error,
) {
	process.clock.Advance(wrappedCallDuration)
	result.Ok = clockedChild{clock: process.clock}
	return result, nil
}

type failingProcess struct {
	Process
}

func (failingProcess) Run(
	_ context.Context,
	_ ProcessCommand,
) (
	result Result[ProcessChild, Error],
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
		Imports{Process: clockedProcess{clock: clock}},
		func(
			ctx context.Context,
			wrapped Imports,
		) error {
			_, err := wrapped.Process.Run(ctx, ProcessCommand{})
			return err
		},
	)
	require.False(t, charged)
}

func TestBudgetProcessRunFailureHasNoChild(t *testing.T) {
	budget := NewBudget(newManualClock())
	wrapped := budget.Wrap(Imports{Process: failingProcess{}})
	started, err := wrapped.Process.Run(t.Context(), ProcessCommand{})
	require.NoError(t, err)
	require.True(t, started.Failed)
	require.Nil(t, started.Ok)
}
