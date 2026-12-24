package boot_test

import (
	"context"
	"os/exec"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"

	"github.com/stretchr/testify/require"
)

func TestKillGroup(t *testing.T) {
	cmd := exec.CommandContext(context.Background(), "sleep", "600")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, cmd.Start())
	pgid := cmd.Process.Pid
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	require.NoError(t, boot.KillGroup(pgid))

	var exit *exec.ExitError
	require.ErrorAs(t, <-exited, &exit)
	require.NoError(t, boot.KillGroup(pgid), "a gone group is not an error")
}

func TestKillProcess(t *testing.T) {
	child := exec.CommandContext(t.Context(), "/bin/sleep", "60")
	require.NoError(t, child.Start())
	require.NoError(t, boot.KillProcess(child.Process.Pid))
	require.ErrorContains(t, child.Wait(), "signal: killed")
	require.ErrorIs(t, boot.KillProcess(child.Process.Pid), syscall.ESRCH)
}
