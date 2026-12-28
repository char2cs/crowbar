package pool_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	wasmmemory "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

const (
	actionExport = "action"
	eventExport  = "on-event"
	deactivate   = "deactivate"
	queueSize    = 64
)

type timer struct {
	after time.Duration
	fire  chan time.Time
}

type fakeClock struct {
	armed chan timer
}

func (c *fakeClock) After(
	d time.Duration,
) <-chan time.Time {
	t := timer{after: d, fire: make(chan time.Time, 1)}
	c.armed <- t
	return t.fire
}

func (c *fakeClock) next(
	t *testing.T,
	after time.Duration,
) timer {
	t.Helper()
	armed := <-c.armed
	require.Equal(t, after, armed.after)
	return armed
}

type record struct {
	export   string
	args     []any
	instance int
	finish   chan error
}

type fakeInstance struct {
	id     int
	opener *fakeOpener
	held   atomic.Bool
	memory atomic.Uint64
}

func (i *fakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	[]any,
	error,
) {
	if export == deactivate {
		i.opener.deactivated <- i.id
		return nil, nil
	}
	rec := record{export: export, args: args, instance: i.id, finish: make(chan error, 1)}
	i.opener.started <- rec
	select {
	case err := <-rec.finish:
		return []any{export}, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (i *fakeInstance) Close(
	context.Context,
) error {
	i.opener.closed <- i.id
	return nil
}

func (i *fakeInstance) Usage() guest.Usage {
	return guest.Usage{Held: i.held.Load(), Memory: i.memory.Load()}
}

type fakeOpener struct {
	mu          sync.Mutex
	instances   []*fakeInstance
	err         error
	started     chan record
	deactivated chan int
	closed      chan int
	unloads     int
}

func (o *fakeOpener) Close(
	context.Context,
) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.unloads++
	return nil
}

func (o *fakeOpener) unloaded() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.unloads
}

func newOpener() *fakeOpener {
	return &fakeOpener{
		started:     make(chan record, queueSize),
		deactivated: make(chan int, queueSize),
		closed:      make(chan int, queueSize),
	}
}

func (o *fakeOpener) Open(
	context.Context,
) (
	opened instance.Instance,
	err error,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.err != nil {
		return nil, o.err
	}
	fake := &fakeInstance{id: len(o.instances) + 1, opener: o}
	o.instances = append(o.instances, fake)
	return fake, nil
}

func (o *fakeOpener) opened() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.instances)
}

func (o *fakeOpener) instance(
	id int,
) *fakeInstance {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.instances[id-1]
}

type fakeReporter struct {
	errs chan error
}

func (r *fakeReporter) Report(
	_ context.Context,
	err error,
) {
	r.errs <- err
}

type outcome struct {
	results []any
	err     error
}

type rig struct {
	pool   pool.Pool
	clock  *fakeClock
	opener *fakeOpener
	kinds  atomic.Int64
}

func (r *rig) distinct(
	lane pool.Lane,
) pool.Demand {
	return pool.Demand{Lane: lane, Kind: fmt.Sprintf("kind-%d", r.kinds.Add(1))}
}

func anyOn(
	lane pool.Lane,
) pool.Demand {
	return pool.Demand{Lane: lane, Kind: "any"}
}

func newRig() *rig {
	clock := &fakeClock{armed: make(chan timer, queueSize)}
	opener := newOpener()
	reporter := &fakeReporter{errs: make(chan error, queueSize)}
	return &rig{pool: pool.New(opener, clock, reporter), clock: clock, opener: opener}
}

func (r *rig) call(
	lane pool.Lane,
	args ...any,
) (
	done chan outcome,
) {
	return r.ask(r.distinct(lane), args...)
}

func (r *rig) ask(
	demand pool.Demand,
	args ...any,
) (
	done chan outcome,
) {
	done = make(chan outcome, 1)
	go func() {
		results, err := r.pool.Caller.Call(context.Background(), demand, actionExport, args...)
		done <- outcome{results: results, err: err}
	}()
	return done
}

func (r *rig) serve(
	lane pool.Lane,
	export string,
) (
	done chan outcome,
) {
	done = make(chan outcome, 1)
	go func() {
		results, err := r.pool.Caller.Serve(context.Background(), r.distinct(lane), export)
		done <- outcome{results: results, err: err}
	}()
	return done
}

func (r *rig) hold(
	lane pool.Lane,
) (
	record,
	<-chan outcome,
) {
	done := r.call(lane)
	return <-r.opener.started, done
}

func (r *rig) holdAfterDelay(
	t *testing.T,
) (
	record,
	<-chan outcome,
) {
	t.Helper()
	done := r.call(pool.User)
	r.clock.next(t, ceiling.UserLaneWait).fire <- time.Time{}
	return <-r.opener.started, done
}

func finish(
	t *testing.T,
	rec record,
	done <-chan outcome,
) {
	t.Helper()
	rec.finish <- nil
	require.NoError(t, (<-done).err)
}

func reason(
	t *testing.T,
	err error,
) string {
	t.Helper()
	var unavailable fault.Unavailable
	require.ErrorAs(t, err, &unavailable)
	return unavailable.Reason
}

func TestCloseUnloadsIdleInstancesAndRefusesCalls(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)

	require.NoError(t, r.pool.Lifecycle.Close(context.Background()))

	require.Equal(t, 1, <-r.opener.closed)
	_, err := r.pool.Caller.Call(context.Background(), anyOn(pool.User), actionExport)
	require.Equal(t, "closed", reason(t, err))
}

func TestCloseClosesTheOpenerOnceTheLastInstanceIsGone(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)

	require.NoError(t, r.pool.Lifecycle.Close(context.Background()))

	require.Zero(t, r.opener.unloaded())
	rec.finish <- nil
	require.NoError(t, (<-done).err)
	require.Equal(t, 1, <-r.opener.closed)
	require.NoError(t, r.pool.Lifecycle.Close(context.Background()))
	require.Equal(t, 1, r.opener.unloaded())
}

func TestCloseReleasesWaiters(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)
	waiting := r.call(pool.Slot)

	require.NoError(t, r.pool.Lifecycle.Close(context.Background()))

	require.Equal(t, "closed", reason(t, (<-waiting).err))
	rec.finish <- nil
	require.NoError(t, (<-done).err)
	require.Equal(t, 1, <-r.opener.closed)
}

type heldCalls struct {
	records []record
	dones   []<-chan outcome
}

func holdLanes(
	r *rig,
	lanes []pool.Lane,
	memory uint64,
) (
	calls heldCalls,
) {
	for i, lane := range lanes {
		rec, done := r.hold(lane)
		r.opener.instance(i + 1).memory.Store(memory)
		calls.records = append(calls.records, rec)
		calls.dones = append(calls.dones, done)
	}
	return calls
}

func (c heldCalls) finish(t *testing.T) {
	t.Helper()
	for i, rec := range c.records {
		finish(t, rec, c.dones[i])
	}
}

func TestStats(t *testing.T) {
	tests := []struct {
		name   string
		lanes  []pool.Lane
		memory uint64
		want   pool.Stats
	}{
		{name: "no instances"},
		{name: "one live instance", lanes: []pool.Lane{pool.Slot}, memory: 64, want: pool.Stats{Instances: 1, Memory: 64}},
		{
			name:   "instances across lanes are summed",
			lanes:  []pool.Lane{pool.Slot, pool.User, pool.Background},
			memory: 10,
			want:   pool.Stats{Instances: 3, Memory: 30},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			calls := holdLanes(r, tt.lanes, tt.memory)

			require.Equal(t, tt.want, r.pool.Lifecycle.Stats())

			calls.finish(t)
		})
	}
}

func TestStatsCountsIdleInstances(t *testing.T) {
	r := newRig()
	calls := holdLanes(r, []pool.Lane{pool.User}, 5)
	calls.finish(t)
	r.clock.next(t, ceiling.IdleUnload)

	require.Equal(t, pool.Stats{Instances: 1, Memory: 5}, r.pool.Lifecycle.Stats())
}

func TestLaneLimits(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{name: "slot lane opens while user and background are busy", run: slotOpensBesideBusyLanes},
		{name: "user lane stops at three with background live", run: userStopsAtSharedLimit},
		{name: "background cannot open when user lane holds three", run: backgroundBlockedByUsers},
		{name: "hard cap of four live instances", run: hardCap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig())
		})
	}
}

func slotOpensBesideBusyLanes(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	user, userDone := r.hold(pool.User)
	background, backgroundDone := r.hold(pool.Background)
	slot, slotDone := r.hold(pool.Slot)

	require.Equal(t, 3, r.opener.opened())
	finish(t, user, userDone)
	finish(t, background, backgroundDone)
	finish(t, slot, slotDone)
}

func userStopsAtSharedLimit(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	background, backgroundDone := r.hold(pool.Background)
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)

	refused := <-r.serve(pool.User, actionExport)

	require.Equal(t, "busy", reason(t, refused.err))
	require.Equal(t, 3, r.opener.opened())
	finish(t, background, backgroundDone)
	finish(t, first, firstDone)
	finish(t, second, secondDone)
}

func backgroundBlockedByUsers(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)
	third, thirdDone := r.holdAfterDelay(t)

	refused := <-r.serve(pool.Background, eventExport)

	require.Equal(t, "busy", reason(t, refused.err))
	finish(t, first, firstDone)
	finish(t, second, secondDone)
	finish(t, third, thirdDone)
}

func hardCap(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	slot, slotDone := r.hold(pool.Slot)
	background, backgroundDone := r.hold(pool.Background)
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)

	refused := <-r.serve(pool.User, actionExport)

	require.Equal(t, 4, r.opener.opened())
	require.Equal(t, "busy", reason(t, refused.err))
	finish(t, slot, slotDone)
	finish(t, background, backgroundDone)
	finish(t, first, firstDone)
	finish(t, second, secondDone)
}

func TestCallRejectsUnknownLane(t *testing.T) {
	tests := []struct {
		name string
		lane pool.Lane
	}{
		{name: "negative", lane: pool.Lane(-1)},
		{name: "past background", lane: pool.Background + 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()

			_, err := r.pool.Caller.Call(context.Background(), anyOn(tt.lane), actionExport)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.Zero(t, r.opener.opened())
		})
	}
}

func TestMemoryRefusalIsUnavailableMemory(t *testing.T) {
	r := newRig()
	r.opener.err = fmt.Errorf("admit: %w", wasmmemory.ErrUnavailable)

	_, err := r.pool.Caller.Call(context.Background(), anyOn(pool.User), actionExport)

	require.Equal(t, "memory", reason(t, err))
}

func TestClosedPoolIsUnavailableClosed(t *testing.T) {
	r := newRig()
	require.NoError(t, r.pool.Lifecycle.Close(context.Background()))

	_, err := r.pool.Caller.Call(context.Background(), anyOn(pool.User), actionExport)

	require.Equal(t, "closed", reason(t, err))
}

func TestCallReturnsResultsAndReusesIdleInstance(t *testing.T) {
	r := newRig()

	for range 2 {
		rec, done := r.hold(pool.User)
		require.Equal(t, 1, rec.instance)
		rec.finish <- nil
		require.Equal(t, []any{actionExport}, (<-done).results)
	}

	require.Equal(t, 1, r.opener.opened())
}

func TestCancelledWaiterLeavesWithoutHoldingAnInstance(t *testing.T) {
	r := newRig()
	first, firstDone := r.hold(pool.Slot)
	ctx, cancel := context.WithCancel(context.Background())
	failed := make(chan error, 1)
	go func() {
		_, err := r.pool.Caller.Call(ctx, anyOn(pool.Slot), actionExport)
		failed <- err
	}()

	cancel()

	require.ErrorIs(t, <-failed, context.Canceled)
	finish(t, first, firstDone)
	next, nextDone := r.hold(pool.Slot)
	require.Equal(t, first.instance, next.instance)
	finish(t, next, nextDone)
}

func TestCallRestartsTheIdleWindow(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)
	stale := r.clock.next(t, ceiling.IdleUnload)

	next, nextDone := r.hold(pool.User)
	finish(t, next, nextDone)
	r.clock.next(t, ceiling.IdleUnload)
	stale.fire <- time.Time{}

	require.NoError(t, r.pool.Lifecycle.Close(t.Context()))
	require.Empty(t, r.opener.deactivated)
}

type exclusiveRun struct {
	inside chan struct{}
	leave  chan struct{}
	result chan error
}

func (e exclusiveRun) hold(
	context.Context,
) error {
	close(e.inside)
	<-e.leave
	return nil
}

func startExclusive(
	r *rig,
) (
	run exclusiveRun,
) {
	run = exclusiveRun{
		inside: make(chan struct{}),
		leave:  make(chan struct{}),
		result: make(chan error, 1),
	}
	go func() { run.result <- r.pool.Excluder.Exclusive(context.Background(), run.hold) }()
	<-run.inside
	return run
}

func admitAsync(
	ctx context.Context,
	r *rig,
	path string,
) (
	blocked chan error,
) {
	blocked = make(chan error, 1)
	go func() { blocked <- admitVia(ctx, r, path) }()
	return blocked
}

func admitVia(
	ctx context.Context,
	r *rig,
	path string,
) (
	err error,
) {
	switch path {
	case "serve":
		_, err = r.pool.Caller.Serve(ctx, anyOn(pool.Slot), actionExport)
	case "background":
		_, err = r.pool.Caller.Background(ctx, "target", actionExport)
	default:
		_, err = r.pool.Caller.Call(ctx, anyOn(pool.Slot), actionExport)
	}
	return err
}

func TestGateBlocksAdmissionDuringExclusive(t *testing.T) {
	for _, path := range []string{"call", "serve", "background"} {
		t.Run(path, func(t *testing.T) {
			r := newRig()
			run := startExclusive(r)
			ctx, cancel := context.WithCancel(context.Background())
			blocked := admitAsync(ctx, r, path)

			cancel()

			require.ErrorIs(t, <-blocked, context.Canceled)
			require.Equal(t, 0, r.opener.opened())
			close(run.leave)
			require.NoError(t, <-run.result)
		})
	}
}

func TestGateAdmitsCallsAfterExclusiveEnds(t *testing.T) {
	r := newRig()
	run := startExclusive(r)
	done := r.call(pool.Slot)

	close(run.leave)

	require.NoError(t, <-run.result)
	finish(t, <-r.opener.started, done)
}

func TestGateSerialisesExclusiveRuns(t *testing.T) {
	r := newRig()
	run := startExclusive(r)
	second := newRunSpy(nil)
	secondResult := make(chan error, 1)
	go func() { secondResult <- r.pool.Excluder.Exclusive(context.Background(), second.run) }()

	require.False(t, second.started())
	close(run.leave)

	require.NoError(t, <-run.result)
	require.NoError(t, <-secondResult)
	require.True(t, second.started())
}

func TestCancelsFailEveryCallOfOneTrace(t *testing.T) {
	r := newRig()
	first := r.callTraced(traceOne, pool.Slot)
	<-r.opener.started
	second := r.callTraced(traceOne, pool.User)
	<-r.opener.started

	require.NoError(t, r.pool.Excluder.FailCall(context.Background(), traceOne, fault.Failed{Reason: "denied"}))

	require.ErrorIs(t, (<-first).err, fault.ErrFailed)
	require.ErrorIs(t, (<-second).err, fault.ErrFailed)
}

func TestCancelsForgetFinishedCalls(t *testing.T) {
	r := newRig()
	first := r.callTraced(traceOne, pool.Slot)
	firstRec := <-r.opener.started
	second := r.callTraced(traceOne, pool.User)
	secondRec := <-r.opener.started
	finish(t, firstRec, first)

	require.NoError(t, r.pool.Excluder.FailCall(context.Background(), traceOne, fault.Failed{Reason: "denied"}))

	require.ErrorIs(t, (<-second).err, fault.ErrFailed)
	secondRec.finish <- nil
}

func TestCancelsLeaveUntracedCallsUnfailable(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)

	err := r.pool.Excluder.FailCall(context.Background(), traceOne, fault.Failed{Reason: "denied"})

	require.ErrorIs(t, err, fault.ErrNotFound)
	finish(t, rec, done)
}
