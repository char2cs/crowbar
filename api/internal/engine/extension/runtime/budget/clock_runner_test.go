package budget

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/deadline"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

type manualTimer struct {
	clock  *manualClock
	due    time.Time
	fire   func()
	active bool
}

func (timer *manualTimer) Stop() (wasActive bool) {
	wasActive = timer.active
	timer.active = false
	return wasActive
}

func (timer *manualTimer) Reset(delay time.Duration) (wasActive bool) {
	wasActive = timer.active
	timer.active = true
	timer.due = timer.clock.now.Add(delay)
	return wasActive
}

type manualClock struct {
	now        time.Time
	cpu        time.Duration
	timers     []*manualTimer
	threadErr  error
	usedErr    error
	usedBefore int
}

func newManualClock() (clock *manualClock) {
	return &manualClock{now: time.Unix(0, 0)}
}

func (clock *manualClock) Now() (now time.Time) {
	return clock.now
}

func (clock *manualClock) AfterFunc(
	delay time.Duration,
	fire func(),
) (
	timer Timer,
) {
	created := &manualTimer{clock: clock, due: clock.now.Add(delay), fire: fire, active: true}
	clock.timers = append(clock.timers, created)
	return created
}

func (clock *manualClock) next(target time.Time) (timer *manualTimer) {
	for _, candidate := range clock.timers {
		due := candidate.active && !candidate.due.After(target)
		earlier := timer == nil || candidate.due.Before(timer.due)
		if due && earlier {
			timer = candidate
		}
	}
	return timer
}

func (clock *manualClock) ThreadCPU() (
	thread cpu.Thread,
	err error,
) {
	if clock.threadErr != nil {
		return nil, clock.threadErr
	}
	return clock, nil
}

func (clock *manualClock) Used() (
	used time.Duration,
	err error,
) {
	if clock.usedErr != nil {
		if clock.usedBefore == 0 {
			return 0, clock.usedErr
		}
		clock.usedBefore--
	}
	return clock.cpu, nil
}

func (clock *manualClock) Advance(elapsed time.Duration) {
	clock.cpu += elapsed
	clock.AdvanceWall(elapsed)
}

func (clock *manualClock) AdvanceWall(elapsed time.Duration) {
	target := clock.now.Add(elapsed)
	for timer := clock.next(target); timer != nil; timer = clock.next(target) {
		clock.now = timer.due
		timer.active = false
		timer.fire()
	}
	clock.now = target
}

var errGuest = errors.New("guest trapped")

type budgetStep struct {
	advance time.Duration
	enter   bool
	leave   bool
}

func playBudget(
	ctx context.Context,
	clock *manualClock,
	steps []budgetStep,
) (
	err error,
) {
	var resumes []func()
	for _, step := range steps {
		clock.Advance(step.advance)
		if step.enter {
			resumes = append(resumes, witabi.EnterHost(ctx))
		}
		if step.leave {
			resumes[len(resumes)-1]()
			resumes = resumes[:len(resumes)-1]
		}
	}
	return ctx.Err()
}

func awaitStop(
	ctx context.Context,
	err error,
) (
	stopped error,
) {
	if err == nil {
		return nil
	}
	<-ctx.Done()
	return errGuest
}

func TestBudgetRun(t *testing.T) {
	tests := []struct {
		name    string
		limits  Limits
		steps   []budgetStep
		wantErr error
	}{
		{
			name:   "within budget",
			limits: Limits{CPU: time.Second, Wall: time.Minute},
			steps:  []budgetStep{{advance: 900 * time.Millisecond}},
		},
		{
			name:    "infinite loop stopped at the cpu budget",
			limits:  Limits{CPU: time.Second, Wall: time.Minute},
			steps:   []budgetStep{{advance: time.Hour}},
			wantErr: ErrCPUBudget,
		},
		{
			name:   "time inside crowbar is not charged",
			limits: Limits{CPU: time.Second, Wall: time.Hour},
			steps: []budgetStep{
				{advance: 600 * time.Millisecond, enter: true},
				{advance: 5 * time.Second, leave: true},
				{advance: 300 * time.Millisecond},
			},
		},
		{
			name:   "many short stretches are more work and not a runaway",
			limits: Limits{CPU: time.Second, Wall: time.Hour},
			steps: slices.Repeat([]budgetStep{
				{advance: 900 * time.Millisecond, enter: true},
				{leave: true},
			}, 100),
		},
		{
			name:   "a runaway after a call into crowbar still runs out",
			limits: Limits{CPU: time.Second, Wall: time.Hour},
			steps: []budgetStep{
				{advance: 600 * time.Millisecond, enter: true},
				{advance: 5 * time.Second, leave: true},
				{advance: time.Second},
			},
			wantErr: ErrCPUBudget,
		},
		{
			name:   "calls that never stop end at the wall clock",
			limits: Limits{CPU: time.Second, Wall: time.Minute},
			steps: slices.Repeat([]budgetStep{
				{advance: 900 * time.Millisecond, enter: true},
				{leave: true},
			}, 100),
			wantErr: ErrWallClock,
		},
		{
			name:   "nested calls resume once",
			limits: Limits{CPU: time.Second, Wall: time.Hour},
			steps: []budgetStep{
				{enter: true},
				{enter: true},
				{advance: 5 * time.Second, leave: true},
				{advance: 5 * time.Second, leave: true},
			},
		},
		{
			name:    "wall clock stops a blocked call",
			limits:  Limits{CPU: time.Second, Wall: time.Minute},
			steps:   []budgetStep{{enter: true}, {advance: time.Minute}},
			wantErr: ErrWallClock,
		},
		{
			name:   "zero cpu limit has no cpu budget",
			limits: Limits{Wall: time.Hour},
			steps:  []budgetStep{{advance: 30 * time.Minute}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			verifyRun(t, test.limits, test.steps, test.wantErr)
		})
	}
}

func verifyRun(
	t *testing.T,
	limits Limits,
	steps []budgetStep,
	wantErr error,
) {
	t.Helper()
	clock := newManualClock()
	budget := New(clock)
	err := budget.Run(
		t.Context(),
		limits,
		func(ctx context.Context) error {
			return awaitStop(ctx, playBudget(ctx, clock, steps))
		},
	)
	if wantErr == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, wantErr)
}

func TestBudgetRunKeepsGuestError(t *testing.T) {
	budget := New(newManualClock())
	err := budget.Run(
		t.Context(),
		Limits{CPU: time.Second},
		func(context.Context) error { return errGuest },
	)
	require.ErrorIs(t, err, errGuest)
	require.NotErrorIs(t, err, ErrCPUBudget)
}

func TestBudgetRunReusable(t *testing.T) {
	clock := newManualClock()
	budget := New(clock)
	limits := Limits{CPU: time.Second}
	err := budget.Run(
		t.Context(),
		limits,
		func(ctx context.Context) error {
			clock.Advance(time.Hour)
			<-ctx.Done()
			return ctx.Err()
		},
	)
	require.ErrorIs(t, err, ErrCPUBudget)
	err = budget.Run(
		t.Context(),
		limits,
		func(ctx context.Context) error {
			clock.Advance(500 * time.Millisecond)
			return ctx.Err()
		},
	)
	require.NoError(t, err)
}

func TestBudgetRunThreadCPUFailure(t *testing.T) {
	errRead := errors.New("clock read failed")
	tests := []struct {
		name   string
		clock  func(clock *manualClock)
		limits Limits
		steps  []budgetStep
	}{
		{
			name:   "thread clock unavailable",
			clock:  func(clock *manualClock) { clock.threadErr = errRead },
			limits: Limits{CPU: time.Second},
		},
		{
			name:   "first read fails",
			clock:  func(clock *manualClock) { clock.usedErr = errRead },
			limits: Limits{CPU: time.Second},
		},
		{
			name: "read fails on resume",
			clock: func(clock *manualClock) {
				clock.usedErr, clock.usedBefore = errRead, 1
			},
			limits: Limits{CPU: time.Second},
			steps:  []budgetStep{{enter: true}, {leave: true}},
		},
		{
			name: "read fails on check",
			clock: func(clock *manualClock) {
				clock.usedErr, clock.usedBefore = errRead, 1
			},
			limits: Limits{CPU: time.Second},
			steps:  []budgetStep{{advance: time.Second}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clock := newManualClock()
			test.clock(clock)
			err := runPlayed(t, clock, test.limits, test.steps)
			require.ErrorIs(t, err, ErrThreadCPU)
			require.ErrorIs(t, err, errRead)
		})
	}
}

func runPlayed(
	t *testing.T,
	clock *manualClock,
	limits Limits,
	steps []budgetStep,
) (
	err error,
) {
	t.Helper()
	budget := New(clock)
	return budget.Run(
		t.Context(),
		limits,
		func(ctx context.Context) error {
			return awaitStop(ctx, playBudget(ctx, clock, steps))
		},
	)
}

type deadlineCase struct {
	name    string
	elapsed time.Duration
	want    error
}

func (tt deadlineCase) check(t *testing.T) {
	clock := newManualClock()
	ctx := deadline.With(t.Context(), clock.Now().Add(time.Minute))

	err := New(clock).Run(ctx, Limits{}, clock.passing(tt.elapsed))

	require.ErrorIs(t, err, tt.want)
}

func (clock *manualClock) passing(
	elapsed time.Duration,
) func(context.Context) error {
	return func(
		ctx context.Context,
	) error {
		clock.AdvanceWall(elapsed)
		return ctx.Err()
	}
}

func TestClockRunner_EndsACallWhenItsClockReachesTheCallDeadline(t *testing.T) {
	tests := []deadlineCase{
		{name: "at the deadline", elapsed: time.Minute, want: context.DeadlineExceeded},
		{name: "short of it", elapsed: time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
