package terminal_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestEngine_UnknownSessionOperations(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(t)
	tests := []struct {
		name string
		call func() error
	}{
		{name: "write", call: func() error { return engine.Write(ctx, "missing", []byte("x")) }},
		{name: "resize", call: func() error { return engine.Resize(ctx, "missing", 80, 24) }},
		{name: "kill", call: func() error { return engine.Kill(ctx, "missing") }},
		{name: "terminate", call: func() error { return engine.TerminateGraceful(ctx, "missing") }},
		{
			name: "screen state",
			call: func() error {
				_, err := engine.ScreenState("missing")
				return err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, tt.call(), terminal.ErrSessionNotFound)
		})
	}
}

func TestEngine_StateOfUnknownSession(t *testing.T) {
	engine := newEngine(t)

	state, ok := engine.StateOf("missing")

	assert.False(t, ok)
	assert.Empty(t, state)
}

func TestEngine_StateOfFollowsAttachment(t *testing.T) {
	engine := newEngine(t)
	id, conn, attached := startShell(t, engine)

	require.Eventually(t, func() bool {
		state, _ := engine.StateOf(id)
		return state == "active"
	}, awaitTimeout, pollInterval)

	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
	state, ok := engine.StateOf(id)
	assert.True(t, ok)
	assert.Equal(t, "detached", state)
}

func TestEngine_WriteReachesCommandSession(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)
	conn := newFakeConn()
	go func() { _ = engine.Attach(context.Background(), id, conn, conn) }()
	t.Cleanup(func() { _ = conn.Close() })

	require.NoError(t, engine.Write(context.Background(), id, []byte("ping-literal\n")))
	require.NoError(t, engine.Resize(context.Background(), id, 100, 40))

	conn.awaitOutput(t, "ping-literal")
}

func TestEngine_ScreenState(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(),
		[]string{"/bin/sh", "-c", "echo visible-text; cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		state, stateErr := engine.ScreenState(id)
		return stateErr == nil && strings.Contains(state.Text, "visible-text")
	}, awaitTimeout, pollInterval)
	assert.True(t, engine.SessionLive(context.Background(), id))
}

func threadFixture(
	t *testing.T,
) (
	r *rig,
	owned []string,
	kept []string,
) {
	t.Helper()
	r = newRig(t)
	other := terminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-2"}
	owned = []string{
		readyShell(t, r, threadOwner(), t.TempDir()),
		readyShell(t, r, threadOwner(), t.TempDir()),
	}
	touch(t, r, owned[0])
	kept = []string{
		readyShell(t, r, other, t.TempDir()),
		readyShell(t, r, spaceOwner(), t.TempDir()),
	}
	return r, owned, kept
}

func TestEngine_KillForThreadEndsItsSessionsAndPersistedState(t *testing.T) {
	r, owned, kept := threadFixture(t)

	r.engine.KillForThread(context.Background(), threadOwner().ThreadID)

	assert.Empty(t, r.engine.ListSessionsForThread(threadOwner().ThreadID))
	assert.False(t, r.hasScrollback(threadOwner(), owned[0]))
	assert.Nil(t, r.row(t, owned[0]))
	assert.ElementsMatch(t, kept, r.engine.ListSessions())
}

func TestEngine_KillForThreadSparesEveryoneElse(t *testing.T) {
	tests := []struct {
		name     string
		threadID string
	}{
		{name: "an unrelated thread id", threadID: "thread-9"},
		{name: "a Space id", threadID: spaceFixtureID},
		{name: "an empty id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, owned, kept := threadFixture(t)

			r.engine.KillForThread(context.Background(), tt.threadID)

			assert.ElementsMatch(t, append(owned, kept...), r.engine.ListSessions())
			assert.True(t, r.hasScrollback(threadOwner(), owned[0]))
		})
	}
}
