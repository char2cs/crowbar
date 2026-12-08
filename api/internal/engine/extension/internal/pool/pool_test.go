package pool_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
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

func (i *fakeInstance) Held() bool { return i.held.Load() }

type fakeOpener struct {
	mu          sync.Mutex
	instances   []*fakeInstance
	err         error
	started     chan record
	deactivated chan int
	closed      chan int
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
	instance pool.Instance,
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
	pool   *pool.Pool
	clock  *fakeClock
	opener *fakeOpener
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
	done = make(chan outcome, 1)
	go func() {
		results, err := r.pool.Call(context.Background(), lane, actionExport, args...)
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
		results, err := r.pool.Serve(context.Background(), lane, export)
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
	r.clock.next(t, model.UserLaneWait).fire <- time.Time{}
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
	var unavailable model.Unavailable
	require.ErrorAs(t, err, &unavailable)
	return unavailable.Reason
}

func TestCloseUnloadsIdleInstancesAndRefusesCalls(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)

	require.NoError(t, r.pool.Close(context.Background()))

	require.Equal(t, 1, <-r.opener.closed)
	_, err := r.pool.Call(context.Background(), pool.User, actionExport)
	require.Equal(t, "closed", reason(t, err))
}

func TestCloseReleasesWaiters(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)
	waiting := r.call(pool.Slot)

	require.NoError(t, r.pool.Close(context.Background()))

	require.Equal(t, "closed", reason(t, (<-waiting).err))
	rec.finish <- nil
	require.NoError(t, (<-done).err)
	require.Equal(t, 1, <-r.opener.closed)
}
