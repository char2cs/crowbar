package pool_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestCallPassesArguments(t *testing.T) {
	r := newRig()

	done := r.call(pool.Slot, "a", 2)
	rec := <-r.opener.started

	require.Equal(t, []any{"a", 2}, rec.args)
	finish(t, rec, done)
}

type instantInstance struct{}

func (instantInstance) Call(
	context.Context,
	string,
	...any,
) (
	[]any,
	error,
) {
	return nil, nil
}

func (instantInstance) Close(context.Context) error { return nil }

func (instantInstance) Usage() guest.Usage { return guest.Usage{} }

type instantOpener struct{}

func (instantOpener) Open(
	context.Context,
) (
	instance.Instance,
	error,
) {
	return instantInstance{}, nil
}

type neverClock struct{}

func (neverClock) After(time.Duration) <-chan time.Time { return nil }

type discardReporter struct{}

func (discardReporter) Report(
	context.Context,
	error,
) {
}

func BenchmarkColdActivation(b *testing.B) {
	ctx := context.Background()
	for range b.N {
		p := pool.New(instantOpener{}, neverClock{}, discardReporter{})
		if _, err := p.Caller.Call(ctx, anyOn(pool.User), actionExport); err != nil {
			b.Fatal(err)
		}
		if err := p.Lifecycle.Close(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWarmCall(b *testing.B) {
	ctx := context.Background()
	p := pool.New(instantOpener{}, neverClock{}, discardReporter{})
	for range b.N {
		if _, err := p.Caller.Call(ctx, anyOn(pool.User), actionExport); err != nil {
			b.Fatal(err)
		}
	}
	if err := p.Lifecycle.Close(ctx); err != nil {
		b.Fatal(err)
	}
}

var errRun = errors.New("run failed")

type runSpy struct {
	ran chan struct{}
	err error
}

func newRunSpy(
	err error,
) *runSpy {
	return &runSpy{ran: make(chan struct{}), err: err}
}

func (s *runSpy) run(
	context.Context,
) error {
	close(s.ran)
	return s.err
}

func (s *runSpy) started() bool {
	select {
	case <-s.ran:
		return true
	default:
		return false
	}
}

func TestExclusiveRunsWithNothingInFlight(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "run succeeds"},
		{name: "run error is returned", err: errRun},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			spy := newRunSpy(tt.err)

			err := r.pool.Excluder.Exclusive(context.Background(), spy.run)

			require.ErrorIs(t, err, tt.err)
			require.True(t, spy.started())
		})
	}
}

func TestExclusiveWaitsForInFlightCalls(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)
	spy := newRunSpy(nil)
	exclusive := make(chan error, 1)
	go func() { exclusive <- r.pool.Excluder.Exclusive(context.Background(), spy.run) }()

	require.False(t, spy.started())
	finish(t, rec, done)

	require.NoError(t, <-exclusive)
	require.True(t, spy.started())
}

func TestExclusiveCancelledWhileWaitingReopensAdmission(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)
	ctx, cancel := context.WithCancel(context.Background())
	exclusive := make(chan error, 1)
	go func() { exclusive <- r.pool.Excluder.Exclusive(ctx, newRunSpy(nil).run) }()

	cancel()

	require.ErrorIs(t, <-exclusive, context.Canceled)
	finish(t, rec, done)
	next, nextDone := r.hold(pool.Slot)
	finish(t, next, nextDone)
}

const traceOne domaintrace.ID = "trace-1"

func (r *rig) callTraced(
	id domaintrace.ID,
	lane pool.Lane,
) (
	done chan outcome,
) {
	done = make(chan outcome, 1)
	ctx := trace.With(context.Background(), id)
	go func() {
		results, err := r.pool.Caller.Call(ctx, anyOn(lane), actionExport)
		done <- outcome{results: results, err: err}
	}()
	return done
}

func (r *rig) finishedTrace(
	t *testing.T,
) {
	t.Helper()
	done := r.callTraced(traceOne, pool.Slot)
	finish(t, <-r.opener.started, done)
}

func TestFailCallEndsTheTracedCallWithTheReason(t *testing.T) {
	r := newRig()
	done := r.callTraced(traceOne, pool.Slot)
	<-r.opener.started

	require.NoError(t, r.pool.Excluder.FailCall(context.Background(), traceOne, fault.Failed{Reason: "needs approval"}))

	got := <-done
	require.ErrorIs(t, got.err, fault.ErrFailed)
	require.ErrorContains(t, got.err, "needs approval")
}

func TestFailCallLeavesOtherTracesRunning(t *testing.T) {
	r := newRig()
	other := r.callTraced("trace-2", pool.User)
	otherRec := <-r.opener.started
	done := r.callTraced(traceOne, pool.Slot)
	<-r.opener.started

	require.NoError(t, r.pool.Excluder.FailCall(context.Background(), traceOne, fault.Failed{Reason: "denied"}))

	require.ErrorIs(t, (<-done).err, fault.ErrFailed)
	finish(t, otherRec, other)
}

func TestFailCallNeverCalledTrace(t *testing.T) {
	r := newRig()

	err := r.pool.Excluder.FailCall(context.Background(), traceOne, fault.Failed{Reason: "late"})

	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestFailCallFinishedTrace(t *testing.T) {
	r := newRig()
	r.finishedTrace(t)

	err := r.pool.Excluder.FailCall(context.Background(), traceOne, fault.Failed{Reason: "late"})

	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestWithTraceNamesTheCallItCarries(t *testing.T) {
	r := newRig()
	ctx := trace.With(context.Background(), "named")
	done := make(chan outcome, 1)
	go func() {
		results, err := r.pool.Caller.Call(ctx, anyOn(pool.Slot), actionExport)
		done <- outcome{results: results, err: err}
	}()
	<-r.opener.started

	wrong := r.pool.Excluder.FailCall(context.Background(), "other", fault.Failed{Reason: "denied"})
	require.ErrorIs(t, wrong, fault.ErrNotFound)
	require.NoError(t, r.pool.Excluder.FailCall(context.Background(), "named", fault.Failed{Reason: "denied"}))

	require.ErrorIs(t, (<-done).err, fault.ErrFailed)
}

var errOpen = errors.New("open failed")

func TestCallReportsOpenFailures(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		check func(
			t *testing.T,
			err error,
		)
	}{
		{
			name: "other",
			err:  errOpen,
			check: func(
				t *testing.T,
				err error,
			) {
				t.Helper()
				require.ErrorIs(t, err, errOpen)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.opener.err = tt.err

			_, err := r.pool.Caller.Call(context.Background(), anyOn(pool.User), actionExport)

			tt.check(t, err)
		})
	}
}

func TestFailedOpenFreesTheLaneForTheNextCall(t *testing.T) {
	r := newRig()
	r.opener.err = errOpen
	_, err := r.pool.Caller.Call(context.Background(), anyOn(pool.User), actionExport)
	require.Error(t, err)
	r.opener.err = nil

	rec, done := r.hold(pool.User)

	require.Equal(t, 1, rec.instance)
	finish(t, rec, done)
}

func (r *rig) background(
	target string,
	args ...any,
) (
	done chan outcome,
) {
	done = make(chan outcome, 1)
	go func() {
		results, err := r.pool.Caller.Background(context.Background(), target, eventExport, args...)
		done <- outcome{results: results, err: err}
	}()
	return done
}

func (r *rig) serveBoth(
	first <-chan outcome,
	second <-chan outcome,
) (
	runs []record,
	outs []outcome,
) {
	for len(outs) < 2 {
		select {
		case rec := <-r.opener.started:
			runs = append(runs, rec)
			rec.finish <- nil
		case out := <-first:
			outs = append(outs, out)
		case out := <-second:
			outs = append(outs, out)
		}
	}
	return runs, outs
}

func TestBackgroundCallsForOneTargetShareTheirOutcome(t *testing.T) {
	r := newRig()
	running, runningDone := r.hold(pool.Background)
	first := r.background("folder-1", 1)
	second := r.background("folder-1", 2)
	finish(t, running, runningDone)

	runs, outs := r.serveBoth(first, second)

	require.NotEmpty(t, runs)
	require.LessOrEqual(t, len(runs), 2)
	for _, out := range outs {
		require.NoError(t, out.err)
		require.Equal(t, []any{eventExport}, out.results)
	}
}

func TestAFailedBackgroundRunBelongsToTheCallThatRanIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig()
		running, runningDone := r.hold(pool.Background)
		first := r.background("folder-1", 1)
		synctest.Wait()
		second := r.background("folder-1", 2)
		synctest.Wait()
		finish(t, running, runningDone)
		failure := &crash.Error{Action: eventExport, Cause: errors.New("unreachable")}

		shared := <-r.opener.started
		shared.finish <- failure

		ran, joined := (<-first).err, (<-second).err
		require.ErrorIs(t, ran, failure)
		require.NotErrorIs(t, ran, instance.ErrJoined)
		require.ErrorIs(t, joined, failure)
		require.ErrorIs(t, joined, instance.ErrJoined)
	})
}

func TestBackgroundCallsForOtherTargetsRunSeparately(t *testing.T) {
	r := newRig()
	running, runningDone := r.hold(pool.Background)
	first := r.background("folder-1", 1)
	second := r.background("folder-2", 2)
	finish(t, running, runningDone)

	one := <-r.opener.started
	one.finish <- nil
	two := <-r.opener.started
	two.finish <- nil

	require.NoError(t, (<-first).err)
	require.NoError(t, (<-second).err)
	require.ElementsMatch(t, [][]any{{1}, {2}}, [][]any{one.args, two.args})
}

func TestBackgroundCallReportsAdmissionFailure(t *testing.T) {
	r := newRig()
	r.opener.err = errOpen

	done := r.background("folder-1")

	require.ErrorIs(t, (<-done).err, errOpen)
}

func TestIdleInstanceIsDeactivatedThenDropped(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)

	r.clock.next(t, ceiling.IdleUnload).fire <- time.Time{}

	require.Equal(t, rec.instance, <-r.opener.deactivated)
	require.Equal(t, rec.instance, <-r.opener.closed)
	next, nextDone := r.hold(pool.User)
	require.NotEqual(t, rec.instance, next.instance)
	finish(t, next, nextDone)
}

func TestIdleInstanceWithOpenHandlesStays(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)
	r.opener.instance(rec.instance).held.Store(true)

	r.clock.next(t, ceiling.IdleUnload).fire <- time.Time{}
	second := r.clock.next(t, ceiling.IdleUnload)
	r.opener.instance(rec.instance).held.Store(false)
	second.fire <- time.Time{}

	require.Equal(t, rec.instance, <-r.opener.deactivated)
	require.Equal(t, rec.instance, <-r.opener.closed)
}

func TestExtraUserInstanceDropsWhileBackgroundStays(t *testing.T) {
	r := newRig()
	background, backgroundDone := r.hold(pool.Background)
	finish(t, background, backgroundDone)
	r.clock.next(t, ceiling.IdleUnload)
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)
	finish(t, first, firstDone)
	firstTimer := r.clock.next(t, ceiling.IdleUnload)
	finish(t, second, secondDone)

	firstTimer.fire <- time.Time{}

	require.Equal(t, first.instance, <-r.opener.deactivated)
	require.Equal(t, first.instance, <-r.opener.closed)
	require.Empty(t, r.opener.closed)
}

func (instantOpener) Close(
	context.Context,
) error {
	return nil
}
