package containment_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

const (
	git   extension.ID = "git"
	other extension.ID = "other"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(
	d time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func (c *fakeClock) set(
	at time.Time,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = at
}

func newFixture() (
	c containment.Containment,
	clock *fakeClock,
) {
	clock = &fakeClock{now: time.Unix(1_000, 0)}
	return containment.New(clock.Now), clock
}

func succeed(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return []any{"done"}, nil
}

func trap(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, &wasmcrash.Error{Action: "call", Cause: errors.New("unreachable")}
}

func rejectArgument(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, errors.New("bad argument")
}

func indexPanic(
	_ context.Context,
) (
	results []any,
	err error,
) {
	var empty []int
	position := len(results)
	return []any{empty[position]}, nil
}

func divisionPanic(
	_ context.Context,
) (
	results []any,
	err error,
) {
	divisor := len(results)
	return []any{1 / divisor}, nil
}

func run(
	c containment.Containment,
	id extension.ID,
	invoke func(ctx context.Context) ([]any, error),
) error {
	_, err := c.Runner.Run(context.Background(), id, invoke)
	return err
}

func TestRunReturnsResultsAndCountsCalls(t *testing.T) {
	c, _ := newFixture()

	results, err := c.Runner.Run(context.Background(), git, succeed)

	require.NoError(t, err)
	require.Equal(t, []any{"done"}, results)
	status := c.Status.Status(git)
	require.Equal(t, crash.StateHealthy, status.State)
	require.Equal(t, uint64(1), status.Counters.Calls)
	require.Zero(t, status.Counters.Crashes)
}

func TestRunPassesPlainErrorsThroughWithoutCrash(t *testing.T) {
	c, _ := newFixture()

	err := run(c, git, rejectArgument)

	require.EqualError(t, err, "bad argument")
	require.Zero(t, c.Status.Status(git).Counters.Crashes)
	require.Equal(t, crash.StateHealthy, c.Status.Status(git).State)
}

func TestRunRecoversPanicsAsCrashes(t *testing.T) {
	tests := []struct {
		name   string
		invoke func(ctx context.Context) ([]any, error)
	}{
		{name: "index out of range", invoke: indexPanic},
		{name: "division by zero", invoke: divisionPanic},
		{name: "runtime trap", invoke: trap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newFixture()

			err := run(c, git, tt.invoke)

			require.ErrorIs(t, err, fault.ErrFailed)
			require.Equal(t, uint64(1), c.Status.Status(git).Counters.Crashes)
			require.Equal(t, crash.StateBackoff, c.Status.Status(git).State)
		})
	}
}

func TestRunRefusesCallsWhileBackingOff(t *testing.T) {
	c, clock := newFixture()
	require.Error(t, run(c, git, trap))

	err := run(c, git, succeed)

	require.ErrorIs(t, err, fault.ErrUnavailable)
	require.Equal(t, uint64(1), c.Status.Status(git).Counters.Calls)

	clock.advance(ceiling.CrashBackoffFirst)
	require.NoError(t, run(c, git, succeed))
	require.Equal(t, crash.StateHealthy, c.Status.Status(git).State)
}

func TestCrashesAreIsolatedPerExtension(t *testing.T) {
	c, _ := newFixture()
	require.Error(t, run(c, git, trap))

	require.NoError(t, run(c, other, succeed))
	require.Equal(t, crash.StateHealthy, c.Status.Status(other).State)
}

func TestRestartLeavesCrashed(t *testing.T) {
	c, clock := newFixture()
	for _, wait := range []time.Duration{ceiling.CrashBackoffFirst, ceiling.CrashBackoffSecond, 0} {
		require.Error(t, run(c, git, trap))
		clock.advance(wait)
	}
	require.Equal(t, crash.StateCrashed, c.Status.Status(git).State)
	require.ErrorIs(t, run(c, git, succeed), fault.ErrUnavailable)

	c.Runner.Restart(git)

	require.Equal(t, crash.StateHealthy, c.Status.Status(git).State)
	require.NoError(t, run(c, git, succeed))
}
