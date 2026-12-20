package procenv_test

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"
	"github.com/char2cs/crowbar/api/internal/testutil/process"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLauncher_Launch_PutsTheChildAndItsDescendantsInOneProcessGroup(t *testing.T) {
	process, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, process.HelperEnv("fork", ""), t.TempDir())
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

var (
	_ discovery.ModelExecutor = (*probeexec.Executor)(nil)
	_ discovery.SlashExecutor = (*probeexec.Executor)(nil)
)

const budgetLimit = 1 << 20

func TestMain(m *testing.M) {
	os.Exit(process.HelperMain(m))
}
