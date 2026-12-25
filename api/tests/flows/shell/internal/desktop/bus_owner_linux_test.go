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

func onAThreadThatEnds(
	do func(),
) (
	thread int,
) {
	ended := make(chan int)
	go func() {
		runtime.LockOSThread()
		if syscall.Gettid() == os.Getpid() {
			ended <- onAThreadThatEnds(do)
			return
		}
		do()
		ended <- syscall.Gettid()
	}()
	return <-ended
}

func threadGone(
	thread int,
) bool {
	_, err := os.Stat(filepath.Join("/proc/self/task", strconv.Itoa(thread)))
	return os.IsNotExist(err)
}

func TestBusOutlivesTheThreadThatAskedForIt(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "bus.pid")
	t.Setenv(double.StubEnv, double.StubBus)
	t.Setenv(double.BusPIDEnv, pidFile)
	var bus *desktop.Bus
	var err error
	thread := onAThreadThatEnds(func() {
		bus, err = desktop.StartBus(context.Background(), os.Args[0], os.Environ())
	})
	require.NoError(t, err)
	require.Eventually(t, func() bool { return threadGone(thread) }, 10*time.Second, time.Millisecond)
	raw, err := os.ReadFile(pidFile)
	require.NoError(t, err)
	pid, err := strconv.Atoi(string(raw))
	require.NoError(t, err)

	require.Never(t, func() bool { return processGone(pid) }, 200*time.Millisecond, 10*time.Millisecond)
	require.NoError(t, bus.Stop())
}
