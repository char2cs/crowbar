package double_test

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestRunBusOwnerPrintsTheBusAddress(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "bus.pid")
	owner := exec.CommandContext(t.Context(), os.Args[0])
	owner.Env = append(os.Environ(), double.StubEnv+"="+double.StubOwner, double.BusPIDEnv+"="+pidFile)
	stdout, err := owner.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, owner.Start())
	t.Cleanup(func() { _ = owner.Process.Kill() })
	address, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, double.StubBusAddress+"\n", address)
	require.FileExists(t, pidFile)
}
