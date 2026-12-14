package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestEngine_CreateCommandFailures(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		wantErr error
	}{
		{name: "binary missing", argv: []string{"crowbar-no-such-binary"}, wantErr: terminal.ErrCommandNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)

			_, err := engine.CreateCommand(
				context.Background(), spaceFixtureID, t.TempDir(), tt.argv, os.Environ(), nil,
			)

			require.ErrorIs(t, err, tt.wantErr)
			require.ErrorIs(t, err, agentport.ErrTerminalCommandNotFound)
			assert.Empty(t, engine.ListSessions())
		})
	}
}

func TestEngine_CreateCommandRejectsEmptyArgv(t *testing.T) {
	engine := newEngine(t)

	_, err := engine.CreateCommand(context.Background(), spaceFixtureID, t.TempDir(), nil, os.Environ(), nil)

	require.Error(t, err)
	assert.Empty(t, engine.ListSessions())
}

func TestEngine_CreateCommandReportsExit(t *testing.T) {
	tests := []struct {
		name       string
		script     string
		wantCode   int
		wantScreen string
	}{
		{name: "success", script: "echo finished-$((5+5))", wantCode: 0, wantScreen: "finished-10"},
		{name: "failure", script: "echo broken; exit 3", wantCode: 3, wantScreen: "broken"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)

			report := runCommand(t, engine, tt.script)

			assert.Equal(t, tt.wantCode, report.code)
			assert.Contains(t, report.screen, tt.wantScreen)
		})
	}
}

func TestEngine_CreateCommandKeysSessionBySpace(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	assert.Equal(t, []string{id}, engine.ListSessionsForSpace(spaceFixtureID))
	assert.Empty(t, engine.ListSessionsForThread(spaceFixtureID+"-thread"))
}

func TestEngine_CreateAfterShutdownIsRefused(t *testing.T) {
	engine := newEngine(t)
	engine.Shutdown(context.Background())

	_, shellErr := engine.Create(context.Background(), terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	_, commandErr := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/true"}, os.Environ(), nil,
	)

	require.ErrorIs(t, shellErr, terminal.ErrShuttingDown)
	require.ErrorIs(t, commandErr, terminal.ErrShuttingDown)
}
