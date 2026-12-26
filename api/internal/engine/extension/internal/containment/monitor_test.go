package containment_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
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
	return containment.New(clock.Now, func(
		extension.ID,
		crash.State,
	) {
	}), clock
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

type change struct {
	id    extension.ID
	state crash.State
}

type changeStep struct {
	advance time.Duration
	invoke  func(ctx context.Context) ([]any, error)
	restart bool
	told    []change
}

func TestStateChangesAreTold(t *testing.T) {
	backoff := []change{{id: git, state: crash.StateBackoff}}
	healthy := []change{{id: git, state: crash.StateHealthy}}
	crashed := []change{{id: git, state: crash.StateCrashed}}
	tests := []struct {
		name  string
		steps []changeStep
	}{
		{name: "ordinary success", steps: []changeStep{{invoke: succeed}, {invoke: succeed}}},
		{name: "a refused argument is not a change", steps: []changeStep{{invoke: rejectArgument}}},
		{name: "crash into backoff", steps: []changeStep{{invoke: trap, told: backoff}, {invoke: succeed}}},
		{
			name: "crash into crashed",
			steps: []changeStep{
				{invoke: trap, told: backoff},
				{advance: ceiling.CrashBackoffFirst, invoke: trap, told: backoff},
				{advance: ceiling.CrashBackoffSecond, invoke: trap, told: crashed},
				{invoke: succeed},
			},
		},
		{name: "restart", steps: []changeStep{{invoke: trap, told: backoff}, {restart: true, told: healthy}, {invoke: succeed}}},
		{
			name: "first success after a backoff",
			steps: []changeStep{
				{invoke: trap, told: backoff},
				{advance: ceiling.CrashBackoffFirst, invoke: rejectArgument},
				{invoke: succeed, told: healthy},
				{invoke: succeed},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifyChanges(t, tt.steps)
		})
	}
}

func verifyChanges(
	t *testing.T,
	steps []changeStep,
) {
	t.Helper()
	clock := &fakeClock{now: time.Unix(1_000, 0)}
	var c containment.Containment
	var told []change
	c = containment.New(clock.Now, func(
		id extension.ID,
		state crash.State,
	) {
		require.Equal(t, state, c.Status.Status(id).State)
		told = append(told, change{id: id, state: state})
	})
	for index, step := range steps {
		told = nil
		clock.advance(step.advance)
		playChange(c, step)
		require.Equal(t, step.told, told, "step %d", index)
	}
}

func playChange(
	c containment.Containment,
	step changeStep,
) {
	if step.restart {
		c.Runner.Restart(git)
		return
	}
	_ = run(c, git, step.invoke)
}

type unapprovedCase struct {
	name  string
	cause error
}

func TestAMissingGrantIsNotACrash(
	t *testing.T,
) {
	tests := []unapprovedCase{
		{"a trap with a missing grant", &wasmcrash.Error{Action: "call", Cause: verdict.Unapproved{Reason: "needs approval: net:example.org"}}},
		{"a joined trap and missing grant", errors.Join(&wasmcrash.Error{Action: "call", Cause: errors.New("closed")}, verdict.Unapproved{Reason: "needs approval: secret"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt unapprovedCase) fail(
	context.Context,
) (
	[]any,
	error,
) {
	return nil, tt.cause
}

func (tt unapprovedCase) check(t *testing.T) {
	c, _ := newFixture()

	for range ceiling.CrashLimit + 2 {
		_, err := c.Runner.Run(context.Background(), git, tt.fail)

		require.ErrorIs(t, err, fault.ErrFailed)
		var unapproved verdict.Unapproved
		require.ErrorAs(t, err, &unapproved)
	}

	held := c.Status.Status(git)
	require.Equal(t, crash.StateHealthy, held.State)
	require.Zero(t, held.Counters.Crashes)
}

func TestDeniedGrantsAreCounted(t *testing.T) {
	c, _ := newFixture()

	c.Runner.Denied(git)
	c.Runner.Denied(git)

	require.Equal(t, 2, c.Status.Status(git).Counters.DeniedGrants)
	require.Zero(t, c.Status.Status(other).Counters.DeniedGrants)
}

func TestARefusedLateWriteIsNotACrash(t *testing.T) {
	c, _ := newFixture()
	refused := &wasmcrash.Error{Action: "call", Cause: fmt.Errorf("status: %w (recovered by wazero)", verdict.Off{Reason: "git is off"})}
	trap := trapped{failure: refused}.call

	for range ceiling.CrashLimit + 2 {
		_, err := c.Runner.Run(context.Background(), git, trap)

		require.ErrorIs(t, err, fault.ErrUnavailable)
	}

	held := c.Status.Status(git)
	require.Equal(t, crash.StateHealthy, held.State)
	require.Zero(t, held.Counters.Crashes)
}

type trapped struct {
	failure error
}

func (tr trapped) call(
	context.Context,
) (
	[]any,
	error,
) {
	return nil, tr.failure
}

func TestACrashIsToldByItsKindAndKeepsItsTrap(t *testing.T) {
	stack := errors.New("wasm error: unreachable\nwasm stack trace:\n\tmain.action()")
	c, _ := newFixture()

	_, err := c.Runner.Run(context.Background(), git, trapped{failure: &wasmcrash.Error{Action: "call", Cause: stack}}.call)

	require.EqualError(t, err, "failed: call crashed: trapped")
	var kept *wasmcrash.Error
	require.ErrorAs(t, err, &kept)
	require.ErrorIs(t, err, stack)
	held := c.Status.Status(git)
	require.Equal(t, "call crashed: trapped", held.Reason)
	require.EqualValues(t, 1, held.Counters.Crashes)
}
