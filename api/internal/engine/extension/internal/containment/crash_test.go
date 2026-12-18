package containment_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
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
		{state: containment.CrashStateBackoff, delay: ceiling.CrashBackoffFirst},
		{state: containment.CrashStateBackoff, delay: ceiling.CrashBackoffSecond},
		{state: containment.CrashStateCrashed},
	}
	for _, step := range steps {
		require.Error(t, run(c, git, trap))
		status := c.Status(git)
		require.Equal(t, step.state, status.State)
		require.Equal(t, step.delay, retryIn(status, clock.Now(), step.state))
		clock.advance(step.delay)
	}
	require.Equal(t, uint64(ceiling.CrashLimit), c.Status(git).Counters.Crashes)
}

func TestCrashesOutsideWindowDoNotAccumulate(t *testing.T) {
	c, clock := newFixture()
	for range ceiling.CrashLimit + 2 {
		require.Error(t, run(c, git, trap))
		clock.advance(ceiling.CrashWindow)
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
