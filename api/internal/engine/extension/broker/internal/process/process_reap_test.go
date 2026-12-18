package process_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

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
		{name: "timeout", script: holdScript, timeout: queueDeadline, want: ceiling.ErrTimeout},
		{name: "call cancelled", script: holdScript, cancel: true, want: fault.ErrCancelled},
		{name: "terminate ignored then killed", script: readyHold, cancel: true, ready: true, want: fault.ErrCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkStop(t, tt) })
	}
}

func TestRunLogLine(t *testing.T) {
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, `exit 2`, "ghp_abcdefghijklmnopqrstuvwxyz0123")
	spec.TraceID = domain.TraceID("trace-1")
	proc := fx.run(t, spec)
	_, err := proc.Wait(context.Background())
	require.NoError(t, err)
	attrs := attributes(nextRecord(t, fx))
	require.Equal(t, "sh", attrs["program"].String())
	require.Equal(t, "sh", attrs["template"].String())
	require.EqualValues(t, 4, attrs["args"].Int64())
	require.Equal(t, fx.dir, attrs["cwd"].String())
	require.EqualValues(t, 2, attrs["exit"].Int64())
	require.Equal(t, "trace-1", attrs["trace"].String())
	require.NotContains(t, attrs["arguments"].String(), "ghp_abcdefghijklmnopqrstuvwxyz0123")
	require.NotContains(t, attrs, "env")
}
