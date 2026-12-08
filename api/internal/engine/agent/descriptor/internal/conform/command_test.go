package conform

import (
	"context"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCommand_ResolvesTheProgramAndKeepsItsEnvironment(t *testing.T) {
	command, err := newCommand([]string{"sh", "-c", "true"}, []string{"A=1"}, "/")

	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(command.Path, "/sh"))
	assert.Equal(t, []string{"sh", "-c", "true"}, command.Args)
	assert.Equal(t, []string{"A=1"}, command.Env)
	assert.Equal(t, "/", command.Dir)
}

func TestNewCommand_AProgramThatDoesNotExistIsRefused(t *testing.T) {
	_, err := newCommand([]string{"/nonexistent/cli"}, nil, "")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "/nonexistent/cli")
}

func TestOwnGroup_MakesTheProcessItsOwnGroupLeader(t *testing.T) {
	assert.True(t, ownGroup().Setpgid)
}

func TestKillOnDone_EndsTheProcessGroupWhenTheContextEnds(t *testing.T) {
	command, err := newCommand([]string{"sh", "-c", "sleep 30 & wait"}, nil, "")
	require.NoError(t, err)
	command.SysProcAttr = ownGroup()
	require.NoError(t, command.Start())
	ctx, cancel := context.WithCancel(t.Context())
	release := killOnDone(ctx, command)
	defer release()

	cancel()

	var exitErr *exec.ExitError
	require.ErrorAs(t, command.Wait(), &exitErr)
	status, ok := exitErr.Sys().(syscall.WaitStatus)
	require.True(t, ok)
	assert.Equal(t, syscall.SIGKILL, status.Signal())
}

func TestKillOnDone_ReleasedBeforeTheContextEndsLeavesTheProcessAlone(t *testing.T) {
	command, err := newCommand([]string{"sh", "-c", "exit 0"}, nil, "")
	require.NoError(t, err)
	require.NoError(t, command.Start())
	ctx, cancel := context.WithCancel(t.Context())
	release := killOnDone(ctx, command)

	assert.True(t, release())
	cancel()

	require.NoError(t, command.Wait())
}
