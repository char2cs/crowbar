package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func threadOwner() terminal.Owner {
	return terminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1"}
}

func spaceOwner() terminal.Owner {
	return terminal.Owner{SpaceID: spaceFixtureID}
}

func TestEngine_DetachPersistsScreenAndRow(t *testing.T) {
	tests := []struct {
		name  string
		owner terminal.Owner
	}{
		{name: "thread owner", owner: threadOwner()},
		{name: "space owner", owner: spaceOwner()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			cwd := t.TempDir()
			id := readyShell(t, r, tt.owner, cwd)
			require.NoError(t, r.engine.Write(context.Background(), id, []byte("echo persisted-marker\n")))
			awaitScreen(t, r.engine, id, "persisted-marker")

			touch(t, r, id)

			row := r.row(t, id)
			require.NotNil(t, row)
			assert.Equal(t, "detached", row.State)
			assert.Equal(t, tt.owner.ThreadID, row.ThreadID)
			assert.Equal(t, tt.owner.SpaceID, row.SpaceID)
			assert.Equal(t, cwd, row.CWD)
			assert.True(t, row.LastActiveAt.After(r.start))
			saved, err := os.ReadFile(r.scrollbackPath(tt.owner, id))
			require.NoError(t, err)
			assert.Contains(t, string(saved), "persisted-marker")
		})
	}
}

func endByKill(
	t *testing.T,
	r *rig,
	id string,
) {
	t.Helper()
	require.NoError(t, r.engine.Kill(context.Background(), id))
}

func endByShellExit(
	t *testing.T,
	r *rig,
	id string,
) {
	t.Helper()
	require.NoError(t, r.engine.Write(context.Background(), id, []byte("exit\n")))
	require.Eventually(t, func() bool {
		return !r.engine.SessionExists(context.Background(), id)
	}, awaitTimeout, pollInterval)
}

func endByKillForThread(
	t *testing.T,
	r *rig,
	_ string,
) {
	t.Helper()
	r.engine.KillForThread(context.Background(), threadOwner().ThreadID)
}

func TestEngine_EndedSessionsDiscardTheirPersistedState(t *testing.T) {
	tests := []struct {
		name string
		end  func(t *testing.T, r *rig, id string)
	}{
		{name: "kill", end: endByKill},
		{name: "shell exit", end: endByShellExit},
		{name: "kill for thread", end: endByKillForThread},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			id := readyShell(t, r, threadOwner(), t.TempDir())
			touch(t, r, id)
			require.NotNil(t, r.row(t, id))
			require.True(t, r.hasScrollback(threadOwner(), id))

			tt.end(t, r, id)

			assert.Nil(t, r.row(t, id))
			assert.False(t, r.hasScrollback(threadOwner(), id))
		})
	}
}

func TestEngine_StoreFailuresDoNotStopSessions(t *testing.T) {
	r := newRig(t)
	id := readyShell(t, r, threadOwner(), t.TempDir())
	r.rows.fail()

	touch(t, r, id)

	assert.True(t, r.engine.SessionLive(context.Background(), id))
	require.NoError(t, r.engine.Kill(context.Background(), id))
	assert.False(t, r.engine.SessionExists(context.Background(), id))
}

func TestEngine_CommandSessionsAreNeverPersisted(t *testing.T) {
	r := newRig(t)
	id, err := r.engine.CreateCommand(context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
	require.NoError(t, err)
	conn := newFakeConn()
	attached := make(chan error, 1)
	go func() { attached <- r.engine.Attach(context.Background(), id, conn, conn) }()
	require.NoError(t, r.engine.Write(context.Background(), id, []byte("typed\n")))
	conn.awaitOutput(t, "typed")
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)

	r.maintain()

	assert.Nil(t, r.row(t, id))
	assert.False(t, r.hasScrollback(spaceOwner(), id))
}
