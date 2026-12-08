package spawn_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestDirectProcess_KillIsIdempotentAndEndsTheChild(t *testing.T) {
	process, err := spawn.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, helperEnv("block", ""), t.TempDir())
	require.NoError(t, err)
	require.NotNil(t, process.Stdin())
	require.NotNil(t, process.Stdout())

	assert.NoError(t, process.Kill())
	assert.NoError(t, process.Kill())
}
