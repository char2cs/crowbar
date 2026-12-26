package wrap_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

const wrappedCallDuration = time.Hour

type wrappedCase struct {
	name    string
	call    string
	charged bool
}

func runWrapped(
	t *testing.T,
	clock *manualClock,
	imports wit.Imports,
	invoke func(ctx context.Context, wrapped wit.Imports) error,
) (
	charged bool,
) {
	t.Helper()
	metered := budget.New(clock)
	wrapped := metered.Wrap(imports)
	err := metered.Run(
		t.Context(),
		budget.Limits{CPU: time.Second},
		func(ctx context.Context) error {
			return invokeThenCheck(ctx, wrapped, invoke)
		},
	)
	return errors.Is(err, budget.ErrCPUBudget)
}

func invokeThenCheck(
	ctx context.Context,
	wrapped wit.Imports,
	invoke func(ctx context.Context, wrapped wit.Imports) error,
) (
	err error,
) {
	if err = invoke(ctx, wrapped); err != nil {
		return err
	}
	return ctx.Err()
}

func TestBudgetWrapKeepsAbsentImportsAbsent(t *testing.T) {
	metered := budget.New(newManualClock())
	wrapped := metered.Wrap(wit.Imports{})
	require.Nil(t, wrapped.Process)
	require.Nil(t, wrapped.Net)
	require.Nil(t, wrapped.Secret)
	require.Nil(t, wrapped.Fs)
}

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
	timer budget.Timer,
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
