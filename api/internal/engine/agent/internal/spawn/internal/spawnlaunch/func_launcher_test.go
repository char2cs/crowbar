package spawnlaunch_test

import (
	"context"
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLauncher_Launch_ACancelledContextStartsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	process, err := spawnlaunch.NewLauncher().Launch(ctx, []string{os.Args[0]}, nil, t.TempDir())

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, process)
}
