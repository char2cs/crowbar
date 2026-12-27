package schedule_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

const (
	git   = extension.ID("git")
	other = extension.ID("other")
)

func forgePoll() schedule.Entry {
	return schedule.Entry{ID: "forge-poll", Every: time.Minute, While: schedule.WhileSpaceOpen}
}

func threadPoll() schedule.Entry {
	return schedule.Entry{ID: "thread-poll", Every: time.Minute, While: schedule.WhileThreadOpen}
}

func space(
	id string,
) schedule.Subject {
	return schedule.Subject{SpaceID: id}
}

func prSweep() schedule.Entry {
	return schedule.Entry{ID: "pr-sweep", Every: 5 * time.Minute, While: schedule.WhileSpaceOpen}
}

func originSync() schedule.Entry {
	return schedule.Entry{ID: "origin-sync", Every: 5 * time.Minute, While: schedule.WhileSpaceOpen}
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
	timers     schedule.Timers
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
		r.timers.Runner.Run(ctx)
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

func TestRegisterAcceptsIntervalsOfOneMinuteOrMore(t *testing.T) {
	tests := []struct {
		name  string
		every time.Duration
	}{
		{name: "one minute", every: time.Minute},
		{name: "five minutes", every: 5 * time.Minute},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := newRig().timers.Registrar.Register(git, []schedule.Entry{{ID: "poll", Every: tc.every}})
			require.NoError(t, err)
		})
	}
}

func TestRegisterRejectsIntervalsBelowOneMinute(t *testing.T) {
	tests := []struct {
		name  string
		every time.Duration
	}{
		{name: "fifty-nine seconds", every: 59 * time.Second},
		{name: "zero", every: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := newRig().timers.Registrar.Register(git, []schedule.Entry{{ID: "poll", Every: tc.every}})
			require.ErrorIs(t, err, fault.ErrInvalid)
		})
	}
}

func TestRegisterOnAnOpenSpaceArmsTheEntriesAndReplacesTheOld(t *testing.T) {
	r := newRig()
	r.timers.Opened.Open(space("s1"))
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll(), prSweep()}))
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{originSync()}))
	r.start(t)
	require.Equal(t, 5*time.Minute, <-r.clock.armed)
	r.advance(5 * time.Minute)
	require.Equal(t, []schedule.Tick{{Extension: git, Event: "timer:origin-sync", Subject: space("s1")}}, r.received(1))
}

func TestUnregisterStopsTheExtensionOnly(t *testing.T) {
	tests := []struct {
		name string
		drop extension.ID
		want schedule.Tick
	}{
		{name: "drop git", drop: git, want: schedule.Tick{Extension: other, Event: "timer:forge-poll", Subject: space("s1")}},
		{name: "drop other", drop: other, want: schedule.Tick{Extension: git, Event: "timer:forge-poll", Subject: space("s1")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.timers.Opened.Open(space("s1"))
			require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll()}))
			require.NoError(t, r.timers.Registrar.Register(other, []schedule.Entry{forgePoll()}))
			r.timers.Registrar.Unregister(tc.drop)
			r.start(t)
			<-r.clock.armed
			r.advance(time.Minute)
			require.Equal(t, []schedule.Tick{tc.want}, r.received(1))
			require.True(t, r.quiet())
		})
	}
}

func TestOpenFiresOncePerOpenSpaceWithThatSpace(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Opened.Open(space("s1"))
	r.timers.Opened.Open(space("s2"))
	r.timers.Opened.Open(space("s2"))
	r.start(t)
	<-r.clock.armed
	r.advance(time.Minute)
	require.ElementsMatch(t, []schedule.Tick{
		{Extension: git, Event: "timer:forge-poll", Subject: space("s1")},
		{Extension: git, Event: "timer:forge-poll", Subject: space("s2")},
	}, r.received(2))
	require.True(t, r.quiet())
}

func TestCloseStopsThatSpaceOnly(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Opened.Open(space("s1"))
	r.timers.Opened.Open(space("s2"))
	r.timers.Opened.Close(space("s1"))
	r.start(t)
	<-r.clock.armed
	r.advance(time.Minute)
	require.Equal(t, []schedule.Tick{{Extension: git, Event: "timer:forge-poll", Subject: space("s2")}}, r.received(1))
	require.True(t, r.quiet())
}

func TestAnEntryForOpenThreadsFiresOncePerOpenThread(t *testing.T) {
	r := newRig()
	r.timers.Opened.Open(space("s1"))
	r.timers.Opened.Open(schedule.Subject{ThreadID: "t1"})
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{threadPoll()}))
	r.timers.Opened.Open(space("s2"))
	r.timers.Opened.Open(schedule.Subject{ThreadID: "t2"})
	r.timers.Opened.Open(schedule.Subject{ThreadID: "t3"})
	r.timers.Opened.Close(schedule.Subject{ThreadID: "t3"})
	r.start(t)
	<-r.clock.armed
	r.advance(time.Minute)
	require.ElementsMatch(t, []schedule.Tick{
		{Extension: git, Event: "timer:thread-poll", Subject: schedule.Subject{ThreadID: "t1"}},
		{Extension: git, Event: "timer:thread-poll", Subject: schedule.Subject{ThreadID: "t2"}},
	}, r.received(2))
	require.True(t, r.quiet())
}

func TestAnOpenThreadFiresNoEntryForOpenSpaces(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Opened.Open(schedule.Subject{ThreadID: "t1"})
	r.start(t)
	r.timers.Opened.Open(space("s1"))
	<-r.clock.armed
	r.advance(time.Minute)
	require.Equal(t, []schedule.Tick{{Extension: git, Event: "timer:forge-poll", Subject: space("s1")}}, r.received(1))
	require.True(t, r.quiet())
}

func TestNoSpaceOpenMeansNoTimer(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Opened.Open(space("s1"))
	r.timers.Opened.Close(space("s1"))
	r.start(t)
	r.timers.Opened.Open(space("s2"))
	require.Equal(t, time.Minute, <-r.clock.armed)
}

func TestRunFiresEachEntryOnItsOwnInterval(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll(), prSweep()}))
	r.timers.Opened.Open(space("s1"))
	r.start(t)
	steps := []struct {
		name string
		want []string
	}{
		{name: "first minute", want: []string{"timer:forge-poll"}},
		{name: "second minute", want: []string{"timer:forge-poll"}},
		{name: "third minute", want: []string{"timer:forge-poll"}},
		{name: "fourth minute", want: []string{"timer:forge-poll"}},
		{name: "fifth minute", want: []string{"timer:forge-poll", "timer:pr-sweep"}},
	}
	for _, step := range steps {
		<-r.clock.armed
		r.advance(time.Minute)
		events := make([]string, 0, len(step.want))
		for _, tick := range r.received(len(step.want)) {
			events = append(events, tick.Event)
		}
		require.ElementsMatch(t, step.want, events, step.name)
	}
}

func TestRunFiresOnceOnWakeFromSleepWithoutCatchingUp(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Opened.Open(space("s1"))
	r.start(t)
	<-r.clock.armed
	r.advance(time.Hour)
	require.Len(t, r.received(1), 1)
	require.Equal(t, time.Minute, <-r.clock.armed)
	require.True(t, r.quiet())
}

func TestRunWaitsUntilTheNearestEntryIsDue(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Registrar.Register(git, []schedule.Entry{prSweep(), forgePoll()}))
	r.timers.Opened.Open(space("s1"))
	r.start(t)
	require.Equal(t, time.Minute, <-r.clock.armed)
}

func TestRunStopsWithItsContext(t *testing.T) {
	r := newRig()
	r.start(t)
	r.stop()
	<-r.done
}
