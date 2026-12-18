package internal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWallClock_TellsRealTime(t *testing.T) {
	before := time.Now()

	now := newWallClock().Now()

	assert.False(t, now.Before(before))
	assert.WithinDuration(t, time.Now(), now, time.Minute)
}

func TestWallClock_AfterAndAfterFuncFire(t *testing.T) {
	fired := make(chan struct{})

	timer := newWallClock().AfterFunc(time.Millisecond, func() { close(fired) })
	defer timer.Stop()

	<-fired
	<-newWallClock().After(time.Millisecond)
}

func TestWallClock_ThreadCPUReadsTheCallingThread(t *testing.T) {
	cpu, err := newWallClock().ThreadCPU()
	require.NoError(t, err)

	used, err := cpu.Used()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, used, time.Duration(0))
}
