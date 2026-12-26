package spawnlaunch_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"
	"github.com/char2cs/crowbar/api/internal/testutil/process"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLauncher_Launch_SpeaksOverTheChildsStdinAndStdout(t *testing.T) {
	child, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, process.HelperEnv("cat", ""), t.TempDir())
	require.NoError(t, err)

	_, err = io.WriteString(child.Stdin(), "ping")
	require.NoError(t, err)
	require.NoError(t, child.Stdin().Close())
	echoed, err := io.ReadAll(child.Stdout())

	require.NoError(t, err)
	assert.Equal(t, "ping", string(echoed))
	assert.NoError(t, child.Kill())
}

func TestLauncher_Launch_AnEmptyArgvIsRefused(t *testing.T) {
	_, err := spawnlaunch.NewLauncher().Launch(context.Background(), nil, nil, t.TempDir())

	assert.ErrorIs(t, err, spawnlaunch.ErrEmptyCommand)
}

func TestLauncher_Launch_AMissingExecutableIsAnError(t *testing.T) {
	_, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{"/definitely/not/here"}, nil, t.TempDir())

	assert.Error(t, err)
}

func TestLauncher_Launch_PutsTheChildAndItsDescendantsInOneProcessGroup(t *testing.T) {
	child, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, process.HelperEnv("fork", ""), t.TempDir())
	require.NoError(t, err)
	reader := bufio.NewReader(child.Stdout())

	var childPID, grandchildPID int
	_, err = fmt.Fscan(reader, &childPID, &grandchildPID)
	require.NoError(t, err)
	group, err := syscall.Getpgid(grandchildPID)

	require.NoError(t, err)
	assert.Equal(t, childPID, group)
	assert.NoError(t, child.Kill())
}
