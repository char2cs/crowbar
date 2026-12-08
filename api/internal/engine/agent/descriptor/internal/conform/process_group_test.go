package conform

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExitCode_ReadsTheCodeOfAFinishedProcess(t *testing.T) {
	failing := exec.CommandContext(t.Context(), "/bin/sh", "-c", "exit 3")
	failure := failing.Run()

	assert.Equal(t, 3, exitCode(failure))
	assert.Zero(t, exitCode(nil))
	assert.Equal(t, failedExitCode, exitCode(errors.New("not an exit")))
}

func TestKillGroup_AnUnstartedCommandIsHarmless(t *testing.T) {
	require.NoError(t, killGroup(exec.CommandContext(t.Context(), "true")))
}

func TestKillGroup_EndsTheProcessAndItsChildren(t *testing.T) {
	command := exec.CommandContext(t.Context(), "/bin/sh", "-c", "sleep 30 & wait")
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, command.Start())

	require.NoError(t, killGroup(command))

	var exitErr *exec.ExitError
	require.ErrorAs(t, command.Wait(), &exitErr)
	assert.False(t, exitErr.Success())
	require.NoError(t, killGroup(command), "a group that is already gone is not an error")
}
