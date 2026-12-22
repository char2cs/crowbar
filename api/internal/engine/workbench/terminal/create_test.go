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
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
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
			require.ErrorIs(t, err, terminalport.ErrCommandNotFound)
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

func TestEngine_FailedBirthReleasesTheReapTracker(t *testing.T) {
	engine := newEngine(t)
	_, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"crowbar-no-such-binary"}, os.Environ(), nil,
	)
	require.Error(t, err)

	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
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

func runWithEnv(
	t *testing.T,
	env []string,
	script string,
) string {
	t.Helper()
	engine := newEngine(t)
	reports := make(chan exitReport, 1)
	_, err := engine.CreateCommand(
		context.Background(),
		spaceFixtureID,
		t.TempDir(),
		[]string{"/bin/sh", "-c", script},
		env,
		exitCollector(reports),
	)
	require.NoError(t, err)
	return (<-reports).screen
}

func TestCreateCommand_AppliesTerminalDefaults(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{name: "adds missing", env: []string{"PATH=" + os.Getenv("PATH")}, want: "T=xterm-256color C=truecolor"},
		{name: "keeps provided", env: []string{"PATH=" + os.Getenv("PATH"), "TERM=vt100", "COLORTERM=24bit"}, want: "T=vt100 C=24bit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screen := runWithEnv(t, tt.env, `echo "T=$TERM C=$COLORTERM"`)

			assert.Contains(t, screen, tt.want)
		})
	}
}

func TestCreateCommand_DefaultsLocaleOnlyWhenAbsent(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{name: "absent", env: []string{"PATH=" + os.Getenv("PATH")}, want: "L=C.UTF-8"},
		{name: "provided", env: []string{"PATH=" + os.Getenv("PATH"), "LANG=fr_FR.UTF-8"}, want: "L=fr_FR.UTF-8"},
		{name: "lc_all counts", env: []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=de_DE.UTF-8"}, want: "L="},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screen := runWithEnv(t, tt.env, `echo "L=$LANG"`)

			assert.Contains(t, screen, tt.want)
		})
	}
}

func TestCreate_ForcesTerminalEnvironment(t *testing.T) {
	t.Setenv("TERM", "dumb")
	t.Setenv("COLORTERM", "")
	engine := newEngine(t)
	id := createProfiled(t, engine, "echo forced-$TERM-$COLORTERM")
	conn := newFakeConn()
	go func() { _ = engine.Attach(context.Background(), id, conn, conn) }()
	t.Cleanup(func() { _ = conn.Close() })

	conn.awaitOutput(t, "forced-xterm-256color-truecolor")
}
