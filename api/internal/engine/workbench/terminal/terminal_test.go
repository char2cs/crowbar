package terminal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestNew_StartsEmpty(t *testing.T) {
	engine := newEngine(t)

	assert.Empty(t, engine.ListSessions())
	assert.False(t, engine.SessionExists(context.Background(), "missing"))
	assert.False(t, engine.SessionLive(context.Background(), "missing"))
}

func TestEngine_CreateIndexesSessionsByOwner(t *testing.T) {
	tests := []struct {
		name         string
		owner        terminal.Owner
		inThreadList bool
		inSpaceList  bool
	}{
		{
			name:         "thread session",
			owner:        terminal.Owner{SpaceID: "space-1", ThreadID: "thread-1"},
			inThreadList: true,
		},
		{
			name:        "space session",
			owner:       terminal.Owner{SpaceID: "space-1"},
			inSpaceList: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)

			id, err := engine.Create(context.Background(), tt.owner, t.TempDir(), "")
			require.NoError(t, err)

			assert.Equal(t, []string{id}, engine.ListSessions())
			assert.Equal(t, tt.inThreadList, len(engine.ListSessionsForThread("thread-1")) == 1)
			assert.Equal(t, tt.inSpaceList, len(engine.ListSessionsForSpace("space-1")) == 1)
			state, ok := engine.StateOf(id)
			assert.True(t, ok)
			assert.Equal(t, "detached", state)
		})
	}
}

func TestEngine_CreateRejectsUnknownProfile(t *testing.T) {
	engine := newEngine(t)

	_, err := engine.Create(context.Background(), terminal.Owner{SpaceID: "space-1"}, t.TempDir(), "missing")

	require.ErrorIs(t, err, terminal.ErrProfileNotFound)
	assert.Empty(t, engine.ListSessions())
}

func TestEngine_CreateRunsProfileStartupCommands(t *testing.T) {
	engine := newEngine(t)
	profile, err := engine.CreateProfile(context.Background(), terminal.Profile{
		Name:            "greeter",
		Shell:           "/bin/sh",
		StartupCommands: []string{"echo startup-$((20+22))"},
	})
	require.NoError(t, err)
	id, err := engine.Create(context.Background(), terminal.Owner{SpaceID: "space-1"}, t.TempDir(), profile.ID)
	require.NoError(t, err)
	conn := newFakeConn()
	attached := make(chan error, 1)

	go func() { attached <- engine.Attach(context.Background(), id, conn, conn) }()
	conn.awaitOutput(t, "startup-42")

	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
}

func TestMain(m *testing.M) {
	testutil.RunWithoutLeaks(m)
}
