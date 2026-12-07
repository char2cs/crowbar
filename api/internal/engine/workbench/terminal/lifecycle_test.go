package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestEngine_EndingASession(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		end  func(engine *terminal.Engine, id string) error
	}{
		{name: "kill", end: func(engine *terminal.Engine, id string) error { return engine.Kill(ctx, id) }},
		{name: "terminate", end: func(engine *terminal.Engine, id string) error { return engine.TerminateGraceful(ctx, id) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			id, err := engine.Create(ctx, terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
			require.NoError(t, err)

			require.NoError(t, tt.end(engine, id))

			assert.False(t, engine.SessionExists(ctx, id))
			assert.Empty(t, engine.ListSessionsForSpace(spaceFixtureID))
			require.ErrorIs(t, tt.end(engine, id), terminal.ErrSessionNotFound)
		})
	}
}

func TestEngine_KillReportsExitToCommandOwner(t *testing.T) {
	engine := newEngine(t)
	reports := make(chan exitReport, 1)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		exitCollector(reports),
	)
	require.NoError(t, err)

	require.NoError(t, engine.Kill(context.Background(), id))

	<-reports
}

func TestEngine_SuspendIgnoresCommandSessions(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	require.NoError(t, engine.Suspend(context.Background(), id))

	state, _ := engine.StateOf(id)
	assert.Equal(t, "detached", state)
}

func TestEngine_SuspendUnknownSessionIsNoOp(t *testing.T) {
	engine := newEngine(t)

	require.NoError(t, engine.Suspend(context.Background(), "missing"))
}

func TestEngine_KillRemovesSuspendedSession(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.Create(context.Background(), terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		require.NoError(t, engine.Suspend(context.Background(), id))
		state, _ := engine.StateOf(id)
		return state == "suspended"
	}, awaitTimeout, pollInterval)

	require.NoError(t, engine.Kill(context.Background(), id))

	assert.False(t, engine.SessionExists(context.Background(), id))
}

func TestEngine_ShutdownEndsEverySession(t *testing.T) {
	engine := newEngine(t)
	ctx := context.Background()
	_, err := engine.Create(ctx, terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	require.NoError(t, err)
	reports := make(chan exitReport, 1)
	_, err = engine.CreateCommand(
		ctx, spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		exitCollector(reports),
	)
	require.NoError(t, err)

	engine.Shutdown()

	assert.Empty(t, engine.ListSessions())
	assert.Len(t, reports, 1)
}
