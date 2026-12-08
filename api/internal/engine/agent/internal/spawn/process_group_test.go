package spawn_test

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestLauncher_Launch_PutsTheChildAndItsDescendantsInOneProcessGroup(t *testing.T) {
	process, err := spawn.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, helperEnv("fork", ""), t.TempDir())
	require.NoError(t, err)
	reader := bufio.NewReader(process.Stdout())

	var childPID, grandchildPID int
	_, err = fmt.Fscan(reader, &childPID, &grandchildPID)
	require.NoError(t, err)
	group, err := syscall.Getpgid(grandchildPID)

	require.NoError(t, err)
	assert.Equal(t, childPID, group)
	assert.NoError(t, process.Kill())
}
