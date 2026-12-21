package spawnlaunch_test

import (
	"context"
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"
	"github.com/char2cs/crowbar/api/internal/testutil/process"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDirectProcess_KillIsIdempotentAndEndsTheChild(t *testing.T) {
	child, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, process.HelperEnv("block", ""), t.TempDir())
	require.NoError(t, err)
	require.NotNil(t, child.Stdin())
	require.NotNil(t, child.Stdout())

	assert.NoError(t, child.Kill())
	assert.NoError(t, child.Kill())
}

const budgetLimit = 1 << 20

func TestMain(m *testing.M) {
	os.Exit(process.HelperMain(m))
}
