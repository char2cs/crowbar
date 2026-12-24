package testkit_test

import (
	"os"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
)

func TestMain(m *testing.M) {
	os.Exit(testkit.BlockedMain(m))
}

func TestABlockedProcessLivesUntilItIsStopped(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), os.Args[0])
	cmd.Env = append(os.Environ(), testkit.BlockedEnv()...)
	require.NoError(t, cmd.Start())

	require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))

	var ended *exec.ExitError
	require.ErrorAs(t, cmd.Wait(), &ended)
	require.Equal(t, "signal: "+syscall.SIGTERM.String(), ended.Error())
}
