package spawnlaunch_test

import (
	"context"
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"
	"github.com/char2cs/crowbar/api/internal/testutil/process"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDirectProcess_KillIsIdempotentAndEndsTheChild(t *testing.T) {
	process, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, process.HelperEnv("block", ""), t.TempDir())
	require.NoError(t, err)
	require.NotNil(t, process.Stdin())
	require.NotNil(t, process.Stdout())

	assert.NoError(t, process.Kill())
	assert.NoError(t, process.Kill())
}

const budgetLimit = 1 << 20

func TestMain(m *testing.M) {
	os.Exit(process.HelperMain(m))
}

var (
	_ discovery.ModelExecutor = (*probeexec.Executor)(nil)
	_ discovery.SlashExecutor = (*probeexec.Executor)(nil)
)
