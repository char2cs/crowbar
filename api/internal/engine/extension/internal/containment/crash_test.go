package containment_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/require"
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
	return nil, &runtime.CrashError{Action: "call", Cause: c.cause}
}

func deadline(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, context.DeadlineExceeded
}

func retryIn(
	status containment.CrashStatus,
	now time.Time,
	state containment.CrashState,
) time.Duration {
	if state == containment.CrashStateCrashed {
		return 0
	}
	return status.RetryAt.Sub(now)
}

func TestBackoffGrowsThenCrashes(t *testing.T) {
	c, clock := newFixture()
	steps := []struct {
		state containment.CrashState
		delay time.Duration
	}{
		{state: containment.CrashStateBackoff, delay: model.CrashBackoffFirst},
		{state: containment.CrashStateBackoff, delay: model.CrashBackoffSecond},
		{state: containment.CrashStateCrashed},
	}
	for _, step := range steps {
		require.Error(t, run(c, git, trap))
		status := c.Status(git)
		require.Equal(t, step.state, status.State)
		require.Equal(t, step.delay, retryIn(status, clock.Now(), step.state))
		clock.advance(step.delay)
	}
	require.Equal(t, uint64(model.CrashLimit), c.Status(git).Counters.Crashes)
}

func TestCrashesOutsideWindowDoNotAccumulate(t *testing.T) {
	c, clock := newFixture()
	for range model.CrashLimit + 2 {
		require.Error(t, run(c, git, trap))
		clock.advance(model.CrashWindow)
	}

	require.Equal(t, containment.CrashStateHealthy, c.Status(git).State)
	require.NoError(t, run(c, git, succeed))
}

func TestTimeoutsAndLimits(t *testing.T) {
	tests := []struct {
		name      string
		run       func(*containment.Containment, context.Context, domain.ExtensionID, func(context.Context) ([]any, error)) ([]any, error)
		invoke    func(ctx context.Context) ([]any, error)
		wantCrash uint64
		wantLimit containment.CrashLimit
		wantState containment.CrashState
	}{
		{
			name:      "pulled wall clock is a timeout",
			run:       (*containment.Containment).RunPulled,
			invoke:    crashing{runtime.ErrWallClock}.call,
			wantLimit: containment.CrashLimitWallClock,
			wantState: containment.CrashStateHealthy,
		},
		{
			name:      "pulled deadline is a timeout",
			run:       (*containment.Containment).RunPulled,
			invoke:    deadline,
			wantLimit: containment.CrashLimitWallClock,
			wantState: containment.CrashStateHealthy,
		},
		{
			name:      "standard wall clock trap is a crash",
			run:       (*containment.Containment).Run,
			invoke:    crashing{runtime.ErrWallClock}.call,
			wantCrash: 1,
			wantLimit: containment.CrashLimitWallClock,
			wantState: containment.CrashStateBackoff,
		},
		{
			name:      "cpu budget on a pulled call is a crash",
			run:       (*containment.Containment).RunPulled,
			invoke:    crashing{runtime.ErrCPUBudget}.call,
			wantCrash: 1,
			wantLimit: containment.CrashLimitCPU,
			wantState: containment.CrashStateBackoff,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newFixture()

			_, err := tt.run(c, context.Background(), git, tt.invoke)

			require.Error(t, err)
			status := c.Status(git)
			require.Equal(t, tt.wantCrash, status.Counters.Crashes)
			require.Equal(t, tt.wantLimit, status.Counters.LastLimit)
			require.Equal(t, tt.wantState, status.State)
		})
	}
}

func TestTimeoutCounterIncrements(t *testing.T) {
	c, _ := newFixture()

	_, first := c.RunPulled(context.Background(), git, crashing{runtime.ErrWallClock}.call)
	_, second := c.RunPulled(context.Background(), git, crashing{errors.Join(runtime.ErrWallClock)}.call)

	require.Error(t, first)
	require.Error(t, second)
	counters := c.Status(git).Counters
	require.Equal(t, uint64(2), counters.Timeouts)
	require.Equal(t, uint64(2), counters.Calls)
}

func TestBackoffGrowsPerCrash(t *testing.T) {
	c, clock := newFixture()
	for _, want := range []time.Duration{model.CrashBackoffFirst, model.CrashBackoffSecond} {
		require.Error(t, run(c, git, trap))

		status := c.Status(git)
		require.Equal(t, containment.CrashStateBackoff, status.State)
		require.Equal(t, want, status.RetryAt.Sub(clock.Now()))
		clock.advance(want)
	}
}

func crashAt(
	t *testing.T,
	c *containment.Containment,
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
		expect containment.CrashState
	}{
		{name: "fresh", at: 0, expect: containment.CrashStateHealthy},
		{
			name:   "inside backoff",
			crash:  []time.Duration{0},
			at:     time.Second - 1,
			expect: containment.CrashStateBackoff,
		},
		{
			name:   "after backoff",
			crash:  []time.Duration{0},
			at:     time.Second,
			expect: containment.CrashStateHealthy,
		},
		{
			name:   "limit inside window",
			crash:  []time.Duration{0, time.Minute, 2 * time.Minute},
			at:     10 * time.Minute,
			expect: containment.CrashStateCrashed,
		},
		{
			name:   "old crash expires",
			crash:  []time.Duration{0, time.Minute, model.CrashWindow},
			at:     model.CrashWindow + time.Hour,
			expect: containment.CrashStateHealthy,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, clock := newFixture()
			start := clock.Now()
			crashAt(t, c, clock, start, tt.crash)
			clock.set(start.Add(tt.at))

			require.Equal(t, tt.expect, c.Status(git).State)
		})
	}
}

func TestCrashRecordRestartClearsHistory(t *testing.T) {
	c, _ := newFixture()
	for range model.CrashLimit {
		require.Error(t, run(c, git, trap))
		c.Restart(git)
	}

	require.Equal(t, containment.CrashStateHealthy, c.Status(git).State)
	require.Error(t, run(c, git, trap))
	require.Equal(t, containment.CrashStateBackoff, c.Status(git).State)
}
