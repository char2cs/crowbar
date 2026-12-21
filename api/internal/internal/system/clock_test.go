package system

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClock_TellsRealTime(t *testing.T) {
	before := time.Now()

	now := NewClock().Now()

	assert.False(t, now.Before(before))
	assert.WithinDuration(t, time.Now(), now, time.Minute)
}

func TestClock_AfterAndAfterFuncFire(t *testing.T) {
	fired := make(chan struct{})

	timer := NewClock().AfterFunc(time.Millisecond, func() { close(fired) })
	defer timer.Stop()

	<-fired
	<-NewClock().After(time.Millisecond)
}

func TestClock_ThreadCPUReadsTheCallingThread(t *testing.T) {
	cpu, err := NewClock().ThreadCPU()
	require.NoError(t, err)

	used, err := cpu.Used()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, used, time.Duration(0))
}
