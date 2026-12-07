package schedule_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

func TestRunFiresEachEntryOnItsOwnInterval(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Register(git, []schedule.Entry{forgePoll(), prSweep()}))
	r.timers.Open("s1")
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
	require.NoError(t, r.timers.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Open("s1")
	r.start(t)
	<-r.clock.armed
	r.advance(time.Hour)
	require.Len(t, r.received(1), 1)
	require.Equal(t, time.Minute, <-r.clock.armed)
	require.True(t, r.quiet())
}

func TestRunWaitsUntilTheNearestEntryIsDue(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Register(git, []schedule.Entry{prSweep(), forgePoll()}))
	r.timers.Open("s1")
	r.start(t)
	require.Equal(t, time.Minute, <-r.clock.armed)
}

func TestRunStopsWithItsContext(t *testing.T) {
	r := newRig()
	r.start(t)
	r.stop()
	<-r.done
}
