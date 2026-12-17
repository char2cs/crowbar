//go:build linux

package wacogo

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	burnFor     = 50 * time.Millisecond
	idleFor     = 100 * time.Millisecond
	idleCeiling = 20 * time.Millisecond
)

type pinnedThread struct {
	cpu  ThreadCPU
	burn chan time.Duration
	idle chan time.Duration
	done chan struct{}
}

func startPinnedThread(t *testing.T) *pinnedThread {
	t.Helper()
	pinned := &pinnedThread{burn: make(chan time.Duration), idle: make(chan time.Duration), done: make(chan struct{})}
	ready := make(chan error, 1)
	go func() {
		defer close(pinned.done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		cpu, err := NewThreadCPU()
		pinned.cpu = cpu
		ready <- err
		if err != nil {
			return
		}
		for spend := range pinned.burn {
			start, _ := cpu.Used()
			for used, _ := cpu.Used(); used-start < spend; used, _ = cpu.Used() {
			}
			pinned.idle <- spend
		}
	}()
	require.NoError(t, <-ready)
	t.Cleanup(func() {
		close(pinned.burn)
		<-pinned.done
	})
	return pinned
}

func TestThreadCPU(t *testing.T) {
	pinned := startPinnedThread(t)
	before, err := pinned.cpu.Used()
	require.NoError(t, err)

	for deadline := time.Now().Add(idleFor); time.Now().Before(deadline); {
	}
	afterIdle, err := pinned.cpu.Used()
	require.NoError(t, err)
	require.Less(t, afterIdle-before, idleCeiling)

	pinned.burn <- burnFor
	<-pinned.idle
	afterBurn, err := pinned.cpu.Used()
	require.NoError(t, err)
	require.GreaterOrEqual(t, afterBurn-afterIdle, burnFor)
}
