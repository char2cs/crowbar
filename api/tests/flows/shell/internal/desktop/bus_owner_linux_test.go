package desktop_test

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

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
