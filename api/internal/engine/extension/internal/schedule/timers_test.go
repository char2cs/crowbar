package schedule_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

const (
	git   = domain.ExtensionID("git")
	other = domain.ExtensionID("other")
)

func forgePoll() schedule.Entry {
	return schedule.Entry{ID: "forge-poll", Every: time.Minute}
}

func prSweep() schedule.Entry {
	return schedule.Entry{ID: "pr-sweep", Every: 5 * time.Minute}
}

func originSync() schedule.Entry {
	return schedule.Entry{ID: "origin-sync", Every: 5 * time.Minute}
}

type fakeClock struct {
	now   time.Time
	armed chan time.Duration
	fired chan time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{
		now:   time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
		armed: make(chan time.Duration, 16),
		fired: make(chan time.Time, 16),
	}
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) After(
	d time.Duration,
) <-chan time.Time {
	c.armed <- d
	return c.fired
}

type fakeDispatcher struct {
	ticks chan schedule.Tick
}

func (d *fakeDispatcher) Dispatch(
	_ context.Context,
	tick schedule.Tick,
) {
	d.ticks <- tick
}

type rig struct {
	timers     *schedule.Timers
	clock      *fakeClock
	dispatcher *fakeDispatcher
	stop       context.CancelFunc
	done       chan struct{}
}

func newRig() *rig {
	clock := newFakeClock()
	dispatcher := &fakeDispatcher{ticks: make(chan schedule.Tick, 16)}
	return &rig{timers: schedule.New(clock, dispatcher), clock: clock, dispatcher: dispatcher}
}

func (r *rig) start(
	t *testing.T,
) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r.stop = cancel
	r.done = make(chan struct{})
	go func() {
		defer close(r.done)
		r.timers.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-r.done
	})
}

func (r *rig) advance(
	d time.Duration,
) {
	r.clock.now = r.clock.now.Add(d)
	r.clock.fired <- r.clock.now
}

func (r *rig) received(
	count int,
) (
	ticks []schedule.Tick,
) {
	for range count {
		ticks = append(ticks, <-r.dispatcher.ticks)
	}
	return ticks
}

func (r *rig) quiet() bool {
	select {
	case <-r.dispatcher.ticks:
		return false
	default:
		return true
	}
}

func TestNewStartsWithNothingScheduled(t *testing.T) {
	r := newRig()
	require.True(t, r.quiet())
}
