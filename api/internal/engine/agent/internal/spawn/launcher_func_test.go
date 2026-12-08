package spawn_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestLauncher_Launch_ACancelledContextStartsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	process, err := spawn.NewLauncher().Launch(ctx, []string{os.Args[0]}, nil, t.TempDir())

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, process)
}
