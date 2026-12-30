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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"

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

func newFixture() (
	c containment.Containment,
	clock *fakeClock,
) {
	clock = &fakeClock{now: time.Unix(1_000, 0)}
	return containment.New(clock.Now, func(
		extension.ID,
		crash.State,
	) {
	}, unheeded), clock
}

func unheeded(
	context.Context,
	extension.ID,
) {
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
			require.Equal(t, crash.StateHealthy, c.Status.Status(git).State)
		})
	}
}

func noStart(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, fmt.Errorf("%w: %w", instance.ErrStart, errors.New("no memory"))
}

func runJob(
	c containment.Containment,
	job string,
	invoke func(ctx context.Context) ([]any, error),
) error {
	_, err := c.Runner.Job(job)(context.Background(), git, invoke)
	return err
}

func failInARow(
	t *testing.T,
	fail func() error,
) {
	t.Helper()
	for range ceiling.FailuresInARow {
		require.Error(t, fail())
	}
}

func TestACrashFailsOnlyItsOwnCall(t *testing.T) {
	c, _ := newFixture()

	for range ceiling.FailuresInARow * 3 {
		require.ErrorIs(t, run(c, git, trap), fault.ErrFailed)
		require.NoError(t, run(c, git, succeed))
	}
	failInARow(t, func() error { return run(c, git, trap) })

	require.NoError(t, run(c, git, succeed))
	require.Equal(t, crash.StateHealthy, c.Status.Status(git).State)
}

func TestABackgroundJobThatKeepsCrashingStopsAlone(t *testing.T) {
	c, _ := newFixture()

	failInARow(t, func() error { return runJob(c, "refresh", trap) })

	require.True(t, c.Status.Stopped(git, "refresh"))
	require.False(t, c.Status.Stopped(git, "prune"))
	require.False(t, c.Status.Stopped(other, "refresh"))
	require.NoError(t, run(c, git, succeed))
	require.NoError(t, runJob(c, "prune", succeed))
}

func TestABackgroundJobIsNotStoppedByOrdinaryErrorsOrByFailuresApart(t *testing.T) {
	c, _ := newFixture()

	failInARow(t, func() error { return runJob(c, "refresh", rejectArgument) })
	for range ceiling.FailuresInARow * 2 {
		require.Error(t, runJob(c, "refresh", trap))
		require.NoError(t, runJob(c, "refresh", succeed))
	}

	require.False(t, c.Status.Stopped(git, "refresh"))
}

func TestAFailureSharedByACallThatJoinedCountsOnce(t *testing.T) {
	c, _ := newFixture()
	joined := trapped{failure: fmt.Errorf("%w: %w", instance.ErrJoined, &wasmcrash.Error{Action: "call", Cause: errors.New("unreachable")})}.call

	failInARow(t, func() error { return runJob(c, "refresh", joined) })

	require.False(t, c.Status.Stopped(git, "refresh"))
	require.Zero(t, c.Status.Status(git).Counters.Crashes)
}

func TestAnExtensionThatCannotStartIsCrashedUntilARestart(t *testing.T) {
	c, _ := newFixture()

	failInARow(t, func() error { return run(c, git, noStart) })

	require.Equal(t, crash.StateCrashed, c.Status.Status(git).State)
	require.ErrorIs(t, run(c, git, succeed), fault.ErrUnavailable)
	require.NoError(t, run(c, other, succeed))

	c.Runner.Restart(git)

	require.NoError(t, run(c, git, succeed))
}

type change struct {
	id    extension.ID
	state crash.State
}

type toldCase struct {
	name string
	play func(c containment.Containment) error
	want []change
}

func TestWhatStopsIsTold(t *testing.T) {
	healthy := []change{{id: git, state: crash.StateHealthy}}
	crashed := []change{{id: git, state: crash.StateCrashed}}
	tests := []toldCase{
		{name: "a crash", play: func(c containment.Containment) error { return run(c, git, trap) }},
		{name: "a job that stops", play: func(c containment.Containment) error { return runJob(c, "refresh", trap) }, want: healthy},
		{name: "an extension that cannot start", play: func(c containment.Containment) error { return run(c, git, noStart) }, want: crashed},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt toldCase) check(t *testing.T) {
	var told []change
	c := containment.New(time.Now, func(
		id extension.ID,
		state crash.State,
	) {
		told = append(told, change{id: id, state: state})
	}, unheeded)

	failInARow(t, func() error { return tt.play(c) })

	require.Equal(t, tt.want, told)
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

	for range ceiling.FailuresInARow + 2 {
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

	for range ceiling.FailuresInARow + 2 {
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
	require.EqualValues(t, 1, held.Counters.Crashes)
}

type reportedCase struct {
	name    string
	answers bool
	call    func(context.Context) ([]any, error)
	want    []extension.ID
}

type reports struct {
	ids []extension.ID
}

func (r *reports) heard(
	_ context.Context,
	id extension.ID,
) {
	r.ids = append(r.ids, id)
}

func silent(
	extension.ID,
	crash.State,
) {
}

func (tt reportedCase) check(t *testing.T) {
	reported := &reports{}
	c := containment.New(time.Now, silent, reported.heard)

	_, err := c.Runner.Run(t.Context(), git, tt.call)

	require.Equal(t, tt.answers, err == nil)
	require.Equal(t, tt.want, reported.ids)
}

func TestEveryCrashThatCountsIsReported(t *testing.T) {
	tests := []reportedCase{
		{name: "a trap", call: trap, want: []extension.ID{git}},
		{name: "a trap the caller did not cause", call: joinedTrap},
		{name: "an answer", call: succeed, answers: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func joinedTrap(
	context.Context,
) (
	[]any,
	error,
) {
	return nil, fmt.Errorf("%w: %w", instance.ErrJoined, &wasmcrash.Error{Action: "call", Cause: errors.New("unreachable")})
}

func TestADroppedEventIsAnnouncedOnce(t *testing.T) {
	var told []change
	c := containment.New(time.Now, func(
		id extension.ID,
		state crash.State,
	) {
		told = append(told, change{id: id, state: state})
	}, unheeded)

	for range ceiling.FailuresInARow - 1 {
		require.False(t, c.Tries.Tried(git, "job.ended #a", "no"))
	}
	require.True(t, c.Tries.Tried(git, "job.ended #a", "no"))

	require.Equal(t, []change{{id: git, state: crash.StateHealthy}}, told)
	require.True(t, c.Status.Stopped(git, "job.ended #a"))
}

func TestAHandledEventForgetsItsTries(t *testing.T) {
	c, _ := newFixture()
	for range ceiling.FailuresInARow - 1 {
		require.False(t, c.Tries.Tried(git, "job.ended #a", "no"))
	}

	c.Tries.Forget(git, "job.ended #a")

	require.False(t, c.Tries.Tried(git, "job.ended #a", "no"))
}
