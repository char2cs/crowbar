package terminal_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var (
	_ agentport.Terminal       = (*terminal.Engine)(nil)
	_ agentport.TerminalScreen = (*terminal.Engine)(nil)
	_ agentport.TerminalProbe  = (*terminal.Engine)(nil)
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
			err := tt.call()
			require.ErrorIs(t, err, terminal.ErrSessionNotFound)
			require.ErrorIs(t, err, agentport.ErrTerminalSessionNotFound)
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

func TestEngine_Screen(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(),
		[]string{"/bin/sh", "-c", "echo visible-text; cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	var gen uint64
	require.Eventually(t, func() bool {
		text, current, changed := engine.Screen(id, 0)
		gen = current
		return changed && strings.Contains(text, "visible-text")
	}, awaitTimeout, pollInterval)

	text, same, changed := engine.Screen(id, gen)
	assert.Empty(t, text)
	assert.Equal(t, gen, same)
	assert.False(t, changed)

	text, zero, changed := engine.Screen("missing", 0)
	assert.Empty(t, text)
	assert.Zero(t, zero)
	assert.False(t, changed)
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

func TestEngine_SessionsOfFolder(t *testing.T) {
	r := newRig(t)
	inFolder := terminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1", FolderID: "folder-1"}
	chatless := terminal.Owner{SpaceID: spaceFixtureID, FolderID: "folder-1"}
	elsewhere := terminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-2", FolderID: "folder-2"}
	threadSession := readyShell(t, r, inFolder, t.TempDir())
	chatlessSession := readyShell(t, r, chatless, t.TempDir())
	readyShell(t, r, elsewhere, t.TempDir())
	readyShell(t, r, threadOwner(), t.TempDir())
	tests := []struct {
		name   string
		folder string
		want   []terminal.FolderSession
	}{
		{
			name:   "lists every session recorded with the folder",
			folder: "folder-1",
			want:   []terminal.FolderSession{{ID: threadSession, ThreadID: "thread-1"}, {ID: chatlessSession}},
		},
		{name: "an unknown folder has none", folder: "folder-9"},
		{name: "an empty id matches nothing", folder: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(t, tt.want, r.engine.SessionsOfFolder(tt.folder))
		})
	}
}

func TestEngine_FolderSurvivesRestart(t *testing.T) {
	first := newRig(t)
	owner := terminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1", FolderID: "folder-1"}
	id := readyShell(t, first, owner, t.TempDir())
	touch(t, first, id)
	require.Equal(t, "folder-1", first.row(t, id).FolderID)
	first.engine.Shutdown(context.Background())

	second := newRigOn(t, first.home, first.rows, terminal.DefaultLimits())
	require.NoError(t, second.engine.RestorePersisted(context.Background()))

	assert.Equal(t, []terminal.FolderSession{{ID: id, ThreadID: "thread-1"}}, second.engine.SessionsOfFolder("folder-1"))
}
