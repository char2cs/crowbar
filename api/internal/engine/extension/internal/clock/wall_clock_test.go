package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWallClock_AfterFunc(t *testing.T) {
	fired := make(chan struct{}, 1)

	wallClock{now: time.Now}.AfterFunc(time.Millisecond, func() { fired <- struct{}{} })

	select {
	case <-fired:
	case <-time.After(time.Minute):
		t.Fatal("the timer never fired")
	}
}

func TestWallClock_AfterFunc_StoppedTimerDoesNotFire(t *testing.T) {
	fired := make(chan struct{}, 1)

	timer := wallClock{now: time.Now}.AfterFunc(time.Hour, func() { fired <- struct{}{} })

	require.True(t, timer.Stop())
	require.Empty(t, fired)
}

func TestWallClock_ThreadCPU(t *testing.T) {
	cpu, err := wallClock{now: time.Now}.ThreadCPU()
	require.NoError(t, err)

	used, err := cpu.Used()
	require.NoError(t, err)
	require.GreaterOrEqual(t, used, time.Duration(0))
}
