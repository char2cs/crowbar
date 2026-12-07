package schedule_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

func TestOpenFiresOncePerOpenSpaceWithThatSpace(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Open("s1")
	r.timers.Open("s2")
	r.timers.Open("s2")
	r.start(t)
	<-r.clock.armed
	r.advance(time.Minute)
	require.ElementsMatch(t, []schedule.Tick{
		{Extension: git, Event: "timer:forge-poll", SpaceID: "s1"},
		{Extension: git, Event: "timer:forge-poll", SpaceID: "s2"},
	}, r.received(2))
	require.True(t, r.quiet())
}

func TestCloseStopsThatSpaceOnly(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Open("s1")
	r.timers.Open("s2")
	r.timers.Close("s1")
	r.start(t)
	<-r.clock.armed
	r.advance(time.Minute)
	require.Equal(t, []schedule.Tick{{Extension: git, Event: "timer:forge-poll", SpaceID: "s2"}}, r.received(1))
	require.True(t, r.quiet())
}

func TestNoSpaceOpenMeansNoTimer(t *testing.T) {
	r := newRig()
	require.NoError(t, r.timers.Register(git, []schedule.Entry{forgePoll()}))
	r.timers.Open("s1")
	r.timers.Close("s1")
	r.start(t)
	r.timers.Open("s2")
	require.Equal(t, time.Minute, <-r.clock.armed)
}
