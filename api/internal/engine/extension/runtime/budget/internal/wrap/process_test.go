package wrap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type clockedProcess struct {
	witprocess.Host
	clock *manualClock
}

func (process clockedProcess) Run(
	_ context.Context,
	_ witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	process.clock.Advance(wrappedCallDuration)
	result.Ok = clockedChild{clock: process.clock}
	return result, nil
}

type failingProcess struct {
	witprocess.Host
}

func (failingProcess) Run(
	_ context.Context,
	_ witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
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
			_, err := wrapped.Process.Run(ctx, witprocess.Command{})
			return err
		},
	)
	require.False(t, charged)
}

func TestBudgetProcessRunFailureHasNoChild(t *testing.T) {
	metered := budget.New(newManualClock())
	wrapped := metered.Wrap(wit.Imports{Process: failingProcess{}})
	started, err := wrapped.Process.Run(t.Context(), witprocess.Command{})
	require.NoError(t, err)
	require.True(t, started.Failed)
	require.Nil(t, started.Ok)
}
