package schedule_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/stretchr/testify/require"
)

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
			err := newRig().timers.Register(git, []schedule.Entry{{ID: "poll", Every: tc.every}})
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
			err := newRig().timers.Register(git, []schedule.Entry{{ID: "poll", Every: tc.every}})
			require.ErrorIs(t, err, model.ErrInvalid)
		})
	}
}

func TestRegisterOnAnOpenSpaceArmsTheEntriesAndReplacesTheOld(t *testing.T) {
	r := newRig()
	r.timers.Open("s1")
	require.NoError(t, r.timers.Register(git, []schedule.Entry{forgePoll(), prSweep()}))
	require.NoError(t, r.timers.Register(git, []schedule.Entry{originSync()}))
	r.start(t)
	require.Equal(t, 5*time.Minute, <-r.clock.armed)
	r.advance(5 * time.Minute)
	require.Equal(t, []schedule.Tick{{Extension: git, Event: "timer:origin-sync", SpaceID: "s1"}}, r.received(1))
}

func TestUnregisterStopsTheExtensionOnly(t *testing.T) {
	tests := []struct {
		name string
		drop domain.ExtensionID
		want schedule.Tick
	}{
		{name: "drop git", drop: git, want: schedule.Tick{Extension: other, Event: "timer:forge-poll", SpaceID: "s1"}},
		{name: "drop other", drop: other, want: schedule.Tick{Extension: git, Event: "timer:forge-poll", SpaceID: "s1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.timers.Open("s1")
			require.NoError(t, r.timers.Register(git, []schedule.Entry{forgePoll()}))
			require.NoError(t, r.timers.Register(other, []schedule.Entry{forgePoll()}))
			r.timers.Unregister(tc.drop)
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
