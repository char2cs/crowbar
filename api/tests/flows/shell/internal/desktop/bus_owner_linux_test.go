package desktop_test

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/desktop"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func processGone(
	pid int,
) bool {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true
	}
	_, afterName, _ := strings.Cut(string(stat), ") ")
	return strings.HasPrefix(afterName, "Z")
}

func TestBusDiesWhenItsOwnerDies(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "bus.pid")
	owner := exec.CommandContext(t.Context(), os.Args[0])
	owner.Env = append(os.Environ(), double.StubEnv+"="+double.StubOwner, double.BusPIDEnv+"="+pidFile)
	stdout, err := owner.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, owner.Start())
	t.Cleanup(func() { _ = owner.Process.Kill() })
	_, err = bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	raw, err := os.ReadFile(pidFile)
	require.NoError(t, err)
	busPID, err := strconv.Atoi(string(raw))
	require.NoError(t, err)
	require.False(t, processGone(busPID))

	require.NoError(t, owner.Process.Kill())

	require.Eventually(t, func() bool { return processGone(busPID) }, 10*time.Second, 10*time.Millisecond)
}

func onAThreadHeldUntil(
	release <-chan struct{},
	do func(),
) (
	thread int,
) {
	ready := make(chan int)
	go func() {
		runtime.LockOSThread()
		if syscall.Gettid() == os.Getpid() {
			ready <- onAThreadHeldUntil(release, do)
			return
		}
		do()
		ready <- syscall.Gettid()
		<-release
	}()
	return <-ready
}

func threadGone(
	thread int,
) bool {
	_, err := os.Stat(filepath.Join("/proc/self/task", strconv.Itoa(thread)))
	return os.IsNotExist(err)
}

func statusOf(
	t *testing.T,
	pid int,
	field string,
) string {
	t.Helper()
	status, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "status"))
	require.NoError(t, err)
	_, rest, found := strings.Cut(string(status), "\n"+field+":")
	require.True(t, found, field)
	value, _, _ := strings.Cut(rest, "\n")
	return strings.TrimSpace(value)
}

func TestBusOutlivesTheThreadThatAskedForIt(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "bus.pid")
	t.Setenv(double.StubEnv, double.StubBus)
	t.Setenv(double.BusPIDEnv, pidFile)
	release := make(chan struct{})
	var bus *desktop.Bus
	var err error
	thread := onAThreadHeldUntil(release, func() {
		bus, err = desktop.StartBus(context.Background(), os.Args[0], os.Environ())
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(pidFile)
	require.NoError(t, err)
	pid, err := strconv.Atoi(string(raw))
	require.NoError(t, err)
	require.NoError(t, syscall.Kill(pid, syscall.SIGSTOP))
	require.Eventually(t, func() bool { return strings.HasPrefix(statusOf(t, pid, "State"), "T") }, 10*time.Second, time.Millisecond)

	close(release)
	require.Eventually(t, func() bool { return threadGone(thread) }, 10*time.Second, time.Millisecond)

	pending, err := strconv.ParseUint(statusOf(t, pid, "ShdPnd"), 16, 64)
	require.NoError(t, err)
	require.Zero(t, pending&(1<<(uint(syscall.SIGTERM)-1)), "the stopped bus holds a SIGTERM")
	require.NoError(t, syscall.Kill(pid, syscall.SIGCONT))
	require.NoError(t, bus.Stop())
}
