package wacogo

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestThreadCPUCountsBusyWork(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cpu := NewThreadCPU()
	before := cpu.Used()
	sink := 0
	for cpu.Used()-before < 5*time.Millisecond {
		sink++
	}
	require.Positive(t, sink)
}

func TestThreadCPUReadableFromOtherGoroutine(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cpu := NewThreadCPU()
	read := make(chan time.Duration)
	go func() { read <- cpu.Used() }()
	require.GreaterOrEqual(t, <-read, time.Duration(0))
}
