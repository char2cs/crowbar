package containment_test

import (
	"context"
	"errors"
	"testing"
	"time"

	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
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

func retryIn(
	status crash.Status,
	now time.Time,
	state crash.State,
) time.Duration {
	if state == crash.StateCrashed {
		return 0
	}
	return status.RetryAt.Sub(now)
}

func TestBackoffGrowsThenCrashes(t *testing.T) {
	c, clock := newFixture()
	steps := []struct {
		state crash.State
		delay time.Duration
	}{
		{state: crash.StateBackoff, delay: ceiling.CrashBackoffFirst},
		{state: crash.StateBackoff, delay: ceiling.CrashBackoffSecond},
		{state: crash.StateCrashed},
	}
	for _, step := range steps {
		require.Error(t, run(c, git, trap))
		status := c.Status.Status(git)
		require.Equal(t, step.state, status.State)
		require.Equal(t, step.delay, retryIn(status, clock.Now(), step.state))
		clock.advance(step.delay)
	}
	require.Equal(t, uint64(ceiling.CrashLimit), c.Status.Status(git).Counters.Crashes)
}

func TestCrashesOutsideWindowDoNotAccumulate(t *testing.T) {
	c, clock := newFixture()
	for range ceiling.CrashLimit + 2 {
		require.Error(t, run(c, git, trap))
		clock.advance(ceiling.CrashWindow)
	}

	require.Equal(t, crash.StateHealthy, c.Status.Status(git).State)
	require.NoError(t, run(c, git, succeed))
}

func TestTimeoutsAndLimits(t *testing.T) {
	tests := []struct {
		name      string
		run       func(context.Context, containment.Containment, extension.ID, func(context.Context) ([]any, error)) ([]any, error)
		invoke    func(ctx context.Context) ([]any, error)
		wantCrash uint64
		wantLimit crash.Limit
		wantState crash.State
	}{
		{
			name:      "pulled wall clock is a timeout",
			run:       runPulled,
			invoke:    crashing{budget.ErrWallClock}.call,
			wantLimit: crash.LimitWallClock,
			wantState: crash.StateHealthy,
		},
		{
			name:      "pulled deadline is a timeout",
			run:       runPulled,
			invoke:    deadline,
			wantLimit: crash.LimitWallClock,
			wantState: crash.StateHealthy,
		},
		{
			name:      "standard wall clock trap is a crash",
			run:       runStandard,
			invoke:    crashing{budget.ErrWallClock}.call,
			wantCrash: 1,
			wantLimit: crash.LimitWallClock,
			wantState: crash.StateBackoff,
		},
		{
			name:      "cpu budget on a pulled call is a crash",
			run:       runPulled,
			invoke:    crashing{budget.ErrCPUBudget}.call,
			wantCrash: 1,
			wantLimit: crash.LimitCPU,
			wantState: crash.StateBackoff,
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
			require.Equal(t, tt.wantState, status.State)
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

func TestBackoffGrowsPerCrash(t *testing.T) {
	c, clock := newFixture()
	for _, want := range []time.Duration{ceiling.CrashBackoffFirst, ceiling.CrashBackoffSecond} {
		require.Error(t, run(c, git, trap))

		status := c.Status.Status(git)
		require.Equal(t, crash.StateBackoff, status.State)
		require.Equal(t, want, status.RetryAt.Sub(clock.Now()))
		clock.advance(want)
	}
}

func crashAt(
	t *testing.T,
	c containment.Containment,
	clock *fakeClock,
	start time.Time,
	offsets []time.Duration,
) {
	t.Helper()
	for _, offset := range offsets {
		clock.set(start.Add(offset))
		require.Error(t, run(c, git, trap))
	}
}

func TestCrashRecordStateTransitions(t *testing.T) {
	tests := []struct {
		name   string
		crash  []time.Duration
		at     time.Duration
		expect crash.State
	}{
		{name: "fresh", at: 0, expect: crash.StateHealthy},
		{
			name:   "inside backoff",
			crash:  []time.Duration{0},
			at:     time.Second - 1,
			expect: crash.StateBackoff,
		},
		{
			name:   "after backoff",
			crash:  []time.Duration{0},
			at:     time.Second,
			expect: crash.StateHealthy,
		},
		{
			name:   "limit inside window",
			crash:  []time.Duration{0, time.Minute, 2 * time.Minute},
			at:     10 * time.Minute,
			expect: crash.StateCrashed,
		},
		{
			name:   "old crash expires",
			crash:  []time.Duration{0, time.Minute, ceiling.CrashWindow},
			at:     ceiling.CrashWindow + time.Hour,
			expect: crash.StateHealthy,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, clock := newFixture()
			start := clock.Now()
			crashAt(t, c, clock, start, tt.crash)
			clock.set(start.Add(tt.at))

			require.Equal(t, tt.expect, c.Status.Status(git).State)
		})
	}
}

func TestCrashRecordRestartClearsHistory(t *testing.T) {
	c, _ := newFixture()
	for range ceiling.CrashLimit {
		require.Error(t, run(c, git, trap))
		c.Runner.Restart(git)
	}

	require.Equal(t, crash.StateHealthy, c.Status.Status(git).State)
	require.Error(t, run(c, git, trap))
	require.Equal(t, crash.StateBackoff, c.Status.Status(git).State)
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
