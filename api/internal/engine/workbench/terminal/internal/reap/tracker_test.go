package reap

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTracker_DrainWithNothingInFlightIsImmediate(t *testing.T) {
	var tracker Tracker
	<-tracker.Drain()
}

func TestTracker_DrainWaitsForEveryAdmittedBirth(t *testing.T) {
	var tracker Tracker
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

func TestTracker_RefusesBirthsOnceDraining(t *testing.T) {
	var tracker Tracker
	<-tracker.Drain()
	assert.ErrorIs(t, tracker.Admit(), ErrShuttingDown)
}

func TestTracker_AbandonReleasesTheBirth(t *testing.T) {
	var tracker Tracker
	require.NoError(t, tracker.Admit())
	tracker.Abandon()
	<-tracker.Drain()
}
