package spawnlaunch_test

import (
	"context"
	"io"
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"
	"github.com/char2cs/crowbar/api/internal/testutil/process"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLauncher_Launch_SpeaksOverTheChildsStdinAndStdout(t *testing.T) {
	process, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, process.HelperEnv("cat", ""), t.TempDir())
	require.NoError(t, err)

	_, err = io.WriteString(process.Stdin(), "ping")
	require.NoError(t, err)
	require.NoError(t, process.Stdin().Close())
	echoed, err := io.ReadAll(process.Stdout())

	require.NoError(t, err)
	assert.Equal(t, "ping", string(echoed))
	assert.NoError(t, process.Kill())
}

func TestLauncher_Launch_AnEmptyArgvIsRefused(t *testing.T) {
	_, err := spawnlaunch.NewLauncher().Launch(context.Background(), nil, nil, t.TempDir())

	assert.ErrorIs(t, err, spawnlaunch.ErrEmptyCommand)
}

func TestLauncher_Launch_AMissingExecutableIsAnError(t *testing.T) {
	_, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{"/definitely/not/here"}, nil, t.TempDir())

	assert.Error(t, err)
}
