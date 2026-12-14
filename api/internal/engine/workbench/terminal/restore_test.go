package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func seedRow(
	t *testing.T,
	r *rig,
	row terminal.StoreSession,
	scrollback string,
) {
	t.Helper()
	require.NoError(t, r.rows.Save(context.Background(), row))
	if scrollback == "" {
		return
	}
	dir := paths.TerminalDir(r.home, row.ThreadID)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, row.ID+".buf"), []byte(scrollback), 0o600))
}

func seedRows(
	t *testing.T,
	r *rig,
	rows []terminal.StoreSession,
) {
	t.Helper()
	for _, row := range rows {
		seedRow(t, r, row, "saved screen")
	}
}

func attachTo(
	t *testing.T,
	engine *terminal.Engine,
	id string,
) (
	conn *fakeConn,
	attached <-chan error,
) {
	t.Helper()
	conn = newFakeConn()
	result := make(chan error, 1)
	go func() { result <- engine.Attach(context.Background(), id, conn, conn) }()
	t.Cleanup(func() { _ = conn.Close() })
	return conn, result
}

func TestEngine_RestorePersistedRoundTrip(t *testing.T) {
	first := newRig(t)
	cwd := t.TempDir()
	id := readyShell(t, first, threadOwner(), cwd)
	require.NoError(t, first.engine.Write(context.Background(), id, []byte("echo restart-crossboundary-marker\n")))
	awaitScreen(t, first.engine, id, "restart-crossboundary-marker")
	touch(t, first, id)
	command, err := first.engine.CreateCommand(context.Background(), spaceFixtureID, cwd, []string{"/bin/cat"}, os.Environ(), nil)
	require.NoError(t, err)
	first.engine.Shutdown(context.Background())

	second := newRigOn(t, first.home, first.rows, terminal.DefaultLimits())
	require.NoError(t, second.engine.RestorePersisted(context.Background()))

	state, ok := second.engine.StateOf(id)
	assert.True(t, ok)
	assert.Equal(t, "suspended", state)
	assert.Contains(t, second.engine.ListSessionsForThread(threadOwner().ThreadID), id)
	assert.False(t, second.engine.SessionLive(context.Background(), id))
	assert.False(t, second.engine.SessionExists(context.Background(), command))
	conn, attached := attachTo(t, second.engine, id)
	conn.awaitOutput(t, "restart-crossboundary-marker")
	require.NoError(t, second.engine.Write(context.Background(), id, []byte("[ . -ef '"+cwd+"' ] && echo restored-cwd-$((6*7))\n")))
	conn.awaitOutput(t, "restored-cwd-42")
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
	assert.Equal(t, "detached", second.row(t, id).State)
}

func assertRestored(
	t *testing.T,
	r *rig,
	ids []string,
) {
	t.Helper()
	for _, id := range ids {
		assert.True(t, r.engine.SessionExists(context.Background(), id), id)
		assert.NotNil(t, r.row(t, id), id)
	}
}

func assertEvicted(
	t *testing.T,
	r *rig,
	ids []string,
) {
	t.Helper()
	for _, id := range ids {
		assert.False(t, r.engine.SessionExists(context.Background(), id), id)
		assert.Nil(t, r.row(t, id), id)
	}
}

func TestEngine_RestorePersistedRows(t *testing.T) {
	base := time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		maxSessions  int
		rows         []terminal.StoreSession
		wantRestored []string
		wantGone     []string
	}{
		{
			name:        "newest rows win the session cap",
			maxSessions: 1,
			rows: []terminal.StoreSession{
				{ID: "older", ThreadID: "thread-a", SpaceID: spaceFixtureID, LastActiveAt: base},
				{ID: "newer", ThreadID: "thread-b", SpaceID: spaceFixtureID, LastActiveAt: base.Add(time.Hour)},
			},
			wantRestored: []string{"newer"},
			wantGone:     []string{"older"},
		},
		{
			name:        "rows without an owner are dropped",
			maxSessions: 10,
			rows: []terminal.StoreSession{
				{ID: "ownerless", LastActiveAt: base},
				{ID: "owned", ThreadID: "thread-a", SpaceID: spaceFixtureID, LastActiveAt: base},
			},
			wantRestored: []string{"owned"},
			wantGone:     []string{"ownerless"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limits := terminal.DefaultLimits()
			limits.MaxSessions = tt.maxSessions
			r := newRigLimited(t, limits)
			seedRows(t, r, tt.rows)

			require.NoError(t, r.engine.RestorePersisted(context.Background()))

			assertRestored(t, r, tt.wantRestored)
			assertEvicted(t, r, tt.wantGone)
		})
	}
}

func TestEngine_RestoredSessionFallsBackWhenItsDirectoryIsGone(t *testing.T) {
	r := newRig(t)
	pinShell(t)
	seedRow(t, r, terminal.StoreSession{
		ID:           "vanished",
		ThreadID:     threadOwner().ThreadID,
		SpaceID:      spaceFixtureID,
		CWD:          filepath.Join(t.TempDir(), "removed"),
		Shell:        "/bin/sh",
		State:        "suspended",
		LastActiveAt: r.clock.Now(),
	}, "")
	require.NoError(t, r.engine.RestorePersisted(context.Background()))

	conn, attached := attachTo(t, r.engine, "vanished")

	conn.awaitOutput(t, "previous directory unavailable")
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
}

func TestEngine_RestorePersistedReportsListFailure(t *testing.T) {
	r := newRig(t)
	r.rows.fail()

	require.ErrorIs(t, r.engine.RestorePersisted(context.Background()), errStoreDown)
}
