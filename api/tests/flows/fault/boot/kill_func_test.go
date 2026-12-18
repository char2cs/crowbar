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
