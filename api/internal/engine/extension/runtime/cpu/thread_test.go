//go:build linux || darwin

package cpu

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
	cpu  Thread
	burn chan time.Duration
	idle chan error
	done chan struct{}
}

func burnThread(
	cpu Thread,
	spend time.Duration,
) (
	err error,
) {
	start, err := cpu.Used()
	if err != nil {
		return err
	}
	for used := start; used-start < spend; {
		if used, err = cpu.Used(); err != nil {
			return err
		}
	}
	return nil
}

func startPinnedThread(t *testing.T) (pinned *pinnedThread) {
	t.Helper()
	pinned = &pinnedThread{burn: make(chan time.Duration), idle: make(chan error), done: make(chan struct{})}
	ready := make(chan error, 1)
	go func() {
		defer close(pinned.done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		cpu, err := New()
		pinned.cpu = cpu
		ready <- err
		if err != nil {
			return
		}
		for spend := range pinned.burn {
			pinned.idle <- burnThread(cpu, spend)
		}
	}()
	require.NoError(t, <-ready)
	t.Cleanup(func() {
		close(pinned.burn)
		<-pinned.done
	})
	return pinned
}

func TestThread(t *testing.T) {
	pinned := startPinnedThread(t)
	before, err := pinned.cpu.Used()
	require.NoError(t, err)

	for deadline := time.Now().Add(idleFor); time.Now().Before(deadline); {
	}
	afterIdle, err := pinned.cpu.Used()
	require.NoError(t, err)
	require.Less(t, afterIdle-before, idleCeiling)

	pinned.burn <- burnFor
	require.NoError(t, <-pinned.idle)
	afterBurn, err := pinned.cpu.Used()
	require.NoError(t, err)
	require.GreaterOrEqual(t, afterBurn-afterIdle, burnFor)
}

func TestNew_MeasuresTheCallingThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cpu, err := New()
	require.NoError(t, err)

	first, err := cpu.Used()
	require.NoError(t, err)
	second, err := cpu.Used()
	require.NoError(t, err)
	require.GreaterOrEqual(t, second, first)
}
