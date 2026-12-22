package process_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestProcessDropKillsTheProcess(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))

	proc.Drop()
	_, err := proc.Wait(context.Background())
	require.ErrorIs(t, err, fault.ErrCancelled)
}

func TestProcessDropFreesTheSlot(t *testing.T) {
	limits := testLimits()
	limits.PerOwner = 1
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	proc.Drop()

	next := fx.run(t, fx.shell(ownerA, `exit 0`))
	code, err := next.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

func TestProcessCallsHonourTheirContext(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := proc.Read(ctx)
	require.ErrorIs(t, err, context.Canceled)
	_, err = proc.Wait(ctx)
	require.ErrorIs(t, err, context.Canceled)
}

type stopCase struct {
	name    string
	script  string
	timeout time.Duration
	cancel  bool
	ready   bool
	want    error
}

func checkStop(
	t *testing.T,
	tt stopCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, tt.script, newGate(t))
	spec.Timeout = tt.timeout
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	proc, err := fx.runner.Run(ctx, spec)
	require.NoError(t, err)
	if tt.ready {
		chunk, readErr := proc.Read(context.Background())
		require.NoError(t, readErr)
		require.Equal(t, "ready\n", string(chunk.Data))
	}
	if tt.cancel {
		cancel()
	}

	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, tt.want)
	_, err = proc.Read(context.Background())
	require.ErrorIs(t, err, tt.want)
	proc.Drop()
}

func TestRunStops(t *testing.T) {
	tests := []stopCase{
		{name: "timeout", script: holdScript, timeout: queueDeadline, want: fault.ErrTimeout},
		{name: "call cancelled", script: holdScript, cancel: true, want: fault.ErrCancelled},
		{name: "terminate ignored then killed", script: readyHold, cancel: true, ready: true, want: fault.ErrCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkStop(t, tt) })
	}
}
