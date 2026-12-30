//go:build testhooks

package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const farFuture = time.Hour

func TestManualClock_AdvanceMovesNow(
	t *testing.T,
) {
	clock := newManualClock()
	before := clock.Now()

	clock.Advance(farFuture)

	assert.GreaterOrEqual(t, clock.Now().Sub(before), farFuture)
}

func TestManualClock_AdvanceFiresDueTimers(
	t *testing.T,
) {
	tests := []struct {
		name    string
		advance time.Duration
		fires   bool
	}{
		{name: "past the deadline", advance: 2 * farFuture, fires: true},
		{name: "short of the deadline", advance: farFuture / 2, fires: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.fires, firesAfter(tt.advance))
		})
	}
}

func firesAfter(
	advance time.Duration,
) bool {
	clock := newManualClock()
	fired := make(chan struct{}, 1)
	clock.AfterFunc(farFuture, func() { fired <- struct{}{} })

	clock.Advance(advance)

	return len(fired) == 1
}

func TestManualClock_SleepMovesNowWhileTimersStandStill(
	t *testing.T,
) {
	clock := newManualClock()
	before := clock.Now()
	fired := clock.After(farFuture)

	clock.Sleep(2 * farFuture)

	assert.GreaterOrEqual(t, clock.Now().Sub(before), 2*farFuture)
	assert.Empty(t, fired)
}

func TestManualClock_SleptTimeDoesNotCountTowardsATimer(
	t *testing.T,
) {
	tests := []struct {
		name    string
		advance time.Duration
		fires   bool
	}{
		{name: "awake for the whole delay", advance: farFuture, fires: true},
		{name: "awake for half of it", advance: farFuture / 2, fires: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := newManualClock()
			fired := clock.After(farFuture)
			clock.Sleep(farFuture)

			clock.Advance(tt.advance)

			assert.Equal(t, tt.fires, len(fired) == 1)
		})
	}
}

func TestManualClock_AfterDeliversOnAdvance(
	t *testing.T,
) {
	clock := newManualClock()
	fired := clock.After(farFuture)

	clock.Advance(farFuture)

	require.NotZero(t, <-fired)
}

func TestManualClock_ThreadCPUReadsTheCallingThread(
	t *testing.T,
) {
	cpu, err := newManualClock().ThreadCPU()
	require.NoError(t, err)

	used, err := cpu.Used()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, used, time.Duration(0))
}
