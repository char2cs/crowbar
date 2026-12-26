package lifecycle

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func drainsImmediately(
	_ *testing.T,
	tracker *Tracker,
) {
	<-tracker.Drain()
}

func drainWaitsForBirths(
	t *testing.T,
	tracker *Tracker,
) {
	t.Helper()
	require.NoError(t, tracker.Admit())
	tracker.Settle()
	idle := tracker.Drain()
	select {
	case <-idle:
		t.Fatal("drain finished while a reaper was still running")
	default:
	}
	tracker.Done()
	<-idle
}

func refusesBirthsWhileDraining(
	t *testing.T,
	tracker *Tracker,
) {
	t.Helper()
	<-tracker.Drain()
	assert.ErrorIs(t, tracker.Admit(), ErrShuttingDown)
}

func abandonReleasesBirth(
	t *testing.T,
	tracker *Tracker,
) {
	t.Helper()
	require.NoError(t, tracker.Admit())
	tracker.Abandon()
	<-tracker.Drain()
}

func TestTracker(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, tracker *Tracker)
	}{
		{name: "drain with nothing in flight is immediate", run: drainsImmediately},
		{name: "drain waits for every admitted birth", run: drainWaitsForBirths},
		{name: "births are refused once draining", run: refusesBirthsWhileDraining},
		{name: "abandon releases the birth", run: abandonReleasesBirth},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var tracker Tracker
			tt.run(t, &tracker)
		})
	}
}
