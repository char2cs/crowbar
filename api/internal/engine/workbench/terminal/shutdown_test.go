package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestEngine_ShutdownPersistsShellsAndDropsCommands(t *testing.T) {
	r := newRig(t)
	shell := readyShell(t, r, threadOwner(), t.TempDir())
	require.NoError(t, r.engine.Write(context.Background(), shell, []byte("echo parked-marker\n")))
	awaitScreen(t, r.engine, shell, "parked-marker")
	command, err := r.engine.CreateCommand(context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
	require.NoError(t, err)

	r.engine.Shutdown(context.Background())

	row := r.row(t, shell)
	require.NotNil(t, row)
	assert.Equal(t, "suspended", row.State)
	assert.Equal(t, threadOwner().ThreadID, row.ThreadID)
	saved, readErr := os.ReadFile(r.scrollbackPath(threadOwner(), shell))
	require.NoError(t, readErr)
	assert.Contains(t, string(saved), "parked-marker")
	assert.Nil(t, r.row(t, command))
	assert.False(t, r.hasScrollback(spaceOwner(), command))
}

func TestEngine_ShutdownRefusesNewSessions(t *testing.T) {
	tests := []struct {
		name   string
		create func(engine *terminal.Engine) error
	}{
		{
			name: "shell",
			create: func(engine *terminal.Engine) error {
				_, err := engine.Create(context.Background(), spaceOwner(), t.TempDir(), "")
				return err
			},
		},
		{
			name: "command",
			create: func(engine *terminal.Engine) error {
				_, err := engine.CreateCommand(context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
				return err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			engine.Shutdown(context.Background())

			require.ErrorIs(t, tt.create(engine), terminal.ErrShuttingDown)
			assert.Empty(t, engine.ListSessions())
		})
	}
}
