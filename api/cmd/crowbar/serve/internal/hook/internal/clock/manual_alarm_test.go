//go:build testhooks

package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type alarmCase struct {
	name string
	pass func(clock *manualClock)
	due  bool
}

func (tt alarmCase) check(t *testing.T) {
	clock := newManualClock()
	require.NoError(t, clock.alarm.Arm(clock.Now().Add(farFuture)))

	tt.pass(clock)

	assert.Equal(t, tt.due, len(clock.alarm.Fired()) == 1)
}

func TestManualAlarm_RingsByTheWallClock(t *testing.T) {
	tests := []alarmCase{
		{name: "time passes awake", pass: func(c *manualClock) { c.Advance(farFuture) }, due: true},
		{name: "time passes asleep", pass: func(c *manualClock) { c.Sleep(farFuture) }, due: true},
		{name: "not enough of it", pass: func(c *manualClock) { c.Sleep(farFuture / 2) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestManualAlarm_AMomentAlreadyPastRingsAtOnce(t *testing.T) {
	clock := newManualClock()

	require.NoError(t, clock.alarm.Arm(clock.Now().Add(-time.Second)))

	assert.Len(t, clock.alarm.Fired(), 1)
}

func TestManualAlarm_AClosedOneNoLongerRings(t *testing.T) {
	clock := newManualClock()
	require.NoError(t, clock.alarm.Arm(clock.Now().Add(farFuture)))

	require.NoError(t, clock.alarm.Close())
	clock.Advance(farFuture)

	assert.Empty(t, clock.alarm.Fired())
}
