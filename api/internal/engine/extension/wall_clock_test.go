package extension

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/stretchr/testify/require"
)

func TestWallClock_Now(t *testing.T) {
	before := time.Now()

	got := clock.NewWall().Now()

	require.False(t, got.Before(before))
	require.False(t, got.After(time.Now()))
}

func TestWallClock_After(t *testing.T) {
	select {
	case fired := <-clock.NewWall().After(time.Millisecond):
		require.False(t, fired.IsZero())
	case <-time.After(time.Minute):
		t.Fatal("the timer never fired")
	}
}

func TestWallClock_AfterFunc(t *testing.T) {
	fired := make(chan struct{}, 1)

	clock.NewWall().AfterFunc(time.Millisecond, func() { fired <- struct{}{} })

	select {
	case <-fired:
	case <-time.After(time.Minute):
		t.Fatal("the timer never fired")
	}
}

func TestWallClock_AfterFunc_StoppedTimerDoesNotFire(t *testing.T) {
	fired := make(chan struct{}, 1)

	timer := clock.NewWall().AfterFunc(time.Hour, func() { fired <- struct{}{} })

	require.True(t, timer.Stop())
	require.Empty(t, fired)
}

func TestWallClock_ThreadCPU(t *testing.T) {
	cpu, err := clock.NewWall().ThreadCPU()
	require.NoError(t, err)

	used, err := cpu.Used()
	require.NoError(t, err)
	require.GreaterOrEqual(t, used, time.Duration(0))
}
