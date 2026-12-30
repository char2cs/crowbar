package identity_test

import (
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

func TestSignal_ReachesOnlyTheProcessItWasTakenFrom(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "cat")
	_, err := cmd.StdinPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	taken, alive, err := identity.Capture(cmd.Process.Pid)
	require.NoError(t, err)
	require.True(t, alive)
	other := taken
	other.Start = "1"

	require.NoError(t, other.Signal(syscall.SIGKILL))
	assert.True(t, taken.Owned(taken.Boot), "another process's number")
	require.NoError(t, taken.Signal(syscall.SIGKILL))

	var exit *exec.ExitError
	require.ErrorAs(t, cmd.Wait(), &exit)
	assert.Equal(t, "signal: killed", exit.String())
	require.NoError(t, taken.Signal(syscall.SIGKILL), "an ended process")
}
