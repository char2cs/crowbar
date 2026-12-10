package engine_test

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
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

func TestEngineExitsWhenTheTestProcessDies(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	owner := exec.CommandContext(t.Context(), exe)
	owner.Env = append(os.Environ(), ownerHelperEnv+"="+t.TempDir())
	stdout, err := owner.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, owner.Start())
	t.Cleanup(func() { _ = owner.Process.Kill() })
	var enginePID int
	_, err = fmt.Fscanln(stdout, &enginePID)
	require.NoError(t, err)
	t.Cleanup(func() { _ = syscall.Kill(-enginePID, syscall.SIGKILL) })
	require.False(t, processGone(enginePID))

	require.NoError(t, owner.Process.Kill())

	require.Eventually(t, func() bool { return processGone(enginePID) }, 10*time.Second, 10*time.Millisecond)
}
