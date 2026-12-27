package containment_test

import (
	"context"
	"errors"
	"testing"

	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

type crashing struct {
	cause error
}

func (c crashing) call(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, &wasmcrash.Error{Action: "call", Cause: c.cause}
}

var errTrapped = errors.New("unreachable")

func leaves(stop context.CancelFunc) { stop() }

func stays(context.CancelFunc) {}

func deadline(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, context.DeadlineExceeded
}

func TestTimeoutsAndLimits(t *testing.T) {
	tests := []struct {
		name      string
		run       func(context.Context, containment.Containment, extension.ID, func(context.Context) ([]any, error)) ([]any, error)
		invoke    func(ctx context.Context) ([]any, error)
		wantCrash uint64
		wantLimit crash.Limit
	}{
		{
			name:      "pulled wall clock is a timeout",
			run:       runPulled,
			invoke:    crashing{budget.ErrWallClock}.call,
			wantLimit: crash.LimitWallClock,
		},
		{
			name:      "pulled deadline is a timeout",
			run:       runPulled,
			invoke:    deadline,
			wantLimit: crash.LimitWallClock,
		},
		{
			name:      "standard wall clock trap is a crash",
			run:       runStandard,
			invoke:    crashing{budget.ErrWallClock}.call,
			wantCrash: 1,
			wantLimit: crash.LimitWallClock,
		},
		{
			name:      "cpu budget on a pulled call is a crash",
			run:       runPulled,
			invoke:    crashing{budget.ErrCPUBudget}.call,
			wantCrash: 1,
			wantLimit: crash.LimitCPU,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newFixture()

			_, err := tt.run(context.Background(), c, git, tt.invoke)

			require.Error(t, err)
			status := c.Status.Status(git)
			require.Equal(t, tt.wantCrash, status.Counters.Crashes)
			require.Equal(t, tt.wantLimit, status.Counters.LastLimit)
			require.Equal(t, crash.StateHealthy, status.State)
		})
	}
}

func TestACallStoppedBecauseItsCallerLeftIsNotACrash(t *testing.T) {
	tests := []struct {
		name  string
		leave func(stop context.CancelFunc)
		cause error
		want  uint64
	}{
		{name: "the caller left", leave: leaves, cause: context.Canceled},
		{name: "the caller still waits", leave: stays, cause: context.Canceled, want: 1},
		{name: "it trapped as the caller left", leave: leaves, cause: errTrapped, want: 1},
		{name: "it ran out of CPU as the caller left", leave: leaves, cause: errors.Join(budget.ErrCPUBudget, context.Canceled), want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newFixture()
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			tt.leave(stop)

			_, err := c.Runner.Run(ctx, git, crashing{tt.cause}.call)

			require.Error(t, err)
			require.Equal(t, tt.want, c.Status.Status(git).Counters.Crashes)
		})
	}
}

func TestTimeoutCounterIncrements(t *testing.T) {
	c, _ := newFixture()

	_, first := c.Runner.RunPulled(context.Background(), git, crashing{budget.ErrWallClock}.call)
	_, second := c.Runner.RunPulled(context.Background(), git, crashing{errors.Join(budget.ErrWallClock)}.call)

	require.Error(t, first)
	require.Error(t, second)
	counters := c.Status.Status(git).Counters
	require.Equal(t, uint64(2), counters.Timeouts)
	require.Equal(t, uint64(2), counters.Calls)
}

func runStandard(
	ctx context.Context,
	c containment.Containment,
	id extension.ID,
	invoke func(context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.Runner.Run(ctx, id, invoke)
}

func runPulled(
	ctx context.Context,
	c containment.Containment,
	id extension.ID,
	invoke func(context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.Runner.RunPulled(ctx, id, invoke)
}
