package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	outputframe "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
)

var (
	_ terminalport.Host         = (*terminal.Engine)(nil)
	_ terminalport.ScreenReader = (*terminal.Engine)(nil)
	_ terminalport.Probe        = (*terminal.Engine)(nil)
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
			require.ErrorIs(t, err, terminalport.ErrSessionNotFound)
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
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil,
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
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(),
		[]string{"/bin/sh", "-c", "echo visible-text; cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		state, stateErr := engine.ScreenState(id)
		return stateErr == nil && strings.Contains(state.Text, "visible-text")
	}, awaitTimeout, pollInterval)
	assert.True(t, engine.SessionLive(context.Background(), id))
}

func TestEngine_AwaitScreen(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(),
		[]string{"/bin/sh", "-c", "cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)
	require.NoError(t, engine.Write(t.Context(), id, []byte("typed-text")))
	typed := func(screen domainterminal.ScreenState) bool { return strings.Contains(screen.Text, "typed-text") }

	require.NoError(t, engine.AwaitScreen(t.Context(), id, typed))
	require.ErrorIs(t, engine.AwaitScreen(t.Context(), "missing", typed), terminal.ErrSessionNotFound)
}

func TestEngine_Screen(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(),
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

func TestEngine_SessionsOfFolder(t *testing.T) {
	r := newRig(t)
	inFolder := domainterminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1", FolderID: "folder-1"}
	chatless := domainterminal.Owner{SpaceID: spaceFixtureID, FolderID: "folder-1"}
	elsewhere := domainterminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-2", FolderID: "folder-2"}
	threadSession := readyShell(t, r, inFolder, t.TempDir())
	chatlessSession := readyShell(t, r, chatless, t.TempDir())
	readyShell(t, r, elsewhere, t.TempDir())
	readyShell(t, r, threadOwner(), t.TempDir())
	tests := []struct {
		name   string
		folder string
		want   []domainterminal.FolderSession
	}{
		{
			name:   "lists every session recorded with the folder",
			folder: "folder-1",
			want:   []domainterminal.FolderSession{{ID: threadSession, ThreadID: "thread-1"}, {ID: chatlessSession}},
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
	owner := domainterminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1", FolderID: "folder-1"}
	id := readyShell(t, first, owner, t.TempDir())
	touch(t, first, id)
	require.Equal(t, "folder-1", first.row(t, id).FolderID)
	first.engine.Shutdown(context.Background())

	second := newRigOn(t, first.home, first.rows, terminal.DefaultLimits())
	require.NoError(t, second.engine.RestorePersisted(context.Background(), noOwnerAbsent))

	assert.Equal(t, []domainterminal.FolderSession{{ID: id, ThreadID: "thread-1"}}, second.engine.SessionsOfFolder("folder-1"))
}

func TestEngine_AttachRestoresSuspendedScreen(t *testing.T) {
	r := newRig(t)
	id := readyShell(t, r, threadOwner(), t.TempDir())
	require.NoError(t, r.engine.Write(context.Background(), id, []byte("echo before-suspend\n")))
	awaitScreen(t, r.engine, id, "before-suspend")
	require.Eventually(t, func() bool {
		require.NoError(t, r.engine.Suspend(context.Background(), id))
		return stateOfSession(r.engine, id) == "suspended"
	}, awaitTimeout, pollInterval)
	require.Equal(t, "suspended", r.row(t, id).State)

	conn := newFakeConn()
	attached := make(chan error, 1)
	go func() { attached <- r.engine.Attach(context.Background(), id, conn, conn) }()
	conn.awaitOutput(t, "before-suspend")

	assert.Equal(t, "active", stateOfSession(r.engine, id))
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
	assert.Equal(t, "detached", r.row(t, id).State)
}

func TestEngine_DetachPersistsScreenAndRow(t *testing.T) {
	tests := []struct {
		name  string
		owner domainterminal.Owner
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

func startShell(
	t *testing.T,
	engine *terminal.Engine,
) (
	id string,
	conn *fakeConn,
	attached <-chan error,
) {
	t.Helper()
	id, err := engine.Create(
		context.Background(),
		domainterminal.Owner{SpaceID: spaceFixtureID},
		t.TempDir(),
		"",
	)
	require.NoError(t, err)
	conn = newFakeConn()
	result := make(chan error, 1)
	go func() { result <- engine.Attach(context.Background(), id, conn, conn) }()
	t.Cleanup(func() { _ = conn.Close() })
	return id, conn, result
}

func TestEngine_AttachRejectsUnknownSession(t *testing.T) {
	engine := newEngine(t)
	conn := newFakeConn()

	err := engine.Attach(context.Background(), "missing", conn, conn)

	require.ErrorIs(t, err, terminal.ErrSessionNotFound)
}

func TestEngine_AttachRelaysInput(t *testing.T) {
	tests := []struct {
		name     string
		messages []map[string]any
		want     string
	}{
		{
			name:     "keystrokes",
			messages: []map[string]any{{"data": "echo typed-$((6*7))\n"}},
			want:     "typed-42",
		},
		{
			name: "resize",
			messages: []map[string]any{
				{"type": "resize", "cols": 101, "rows": 31},
				{"data": "stty size\n"},
			},
			want: "31 101",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			_, conn, _ := startShell(t, engine)

			conn.sendAll(t, tt.messages)

			conn.awaitOutput(t, tt.want)
		})
	}
}

func TestEngine_AttachDeliversExitFrame(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.Create(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	require.NoError(t, err)
	conn := newFakeConn()
	attached := make(chan error, 1)
	go func() { attached <- engine.Attach(context.Background(), id, conn, conn) }()

	conn.send(t, map[string]any{"data": "exit 7\n"})

	frame := conn.awaitFrame(t, func(frame receivedFrame) bool { return frame.kind == websocket.TextMessage })
	var message struct {
		Type string `json:"type"`
		Code int    `json:"code"`
	}
	require.NoError(t, json.Unmarshal(frame.data, &message))
	assert.Equal(t, "exit", message.Type)
	assert.Equal(t, 7, message.Code)
	require.NoError(t, <-attached)
}

func TestEngine_AttachThemeMessagePersistsHostTheme(t *testing.T) {
	engine := newEngine(t)
	_, conn, _ := startShell(t, engine)

	conn.send(t, map[string]any{"type": "theme", "bg": "#101010", "fg": "#eeeeee", "dark": true})
	conn.send(t, map[string]any{"data": "echo themed-$((2+2))\n"})
	conn.awaitOutput(t, "themed-4")

	theme, err := engine.HostTheme(context.Background())
	require.NoError(t, err)
	assert.Equal(t, terminal.Theme{Background: "#101010", Foreground: "#eeeeee"}, theme)
}

func TestEngine_AttachIgnoresMalformedMessages(t *testing.T) {
	engine := newEngine(t)
	_, conn, _ := startShell(t, engine)

	conn.inbox <- []byte("not json")
	conn.send(t, map[string]any{"data": "echo alive-$((3+4))\n"})

	conn.awaitOutput(t, "alive-7")
}

func TestEngine_AttachRestoresSuspendedSession(t *testing.T) {
	engine := newEngine(t)
	id, conn, attached := startShell(t, engine)
	conn.send(t, map[string]any{"data": "echo before-suspend\n"})
	conn.awaitOutput(t, "before-suspend")
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)

	require.Eventually(t, func() bool {
		require.NoError(t, engine.Suspend(context.Background(), id))
		state, _ := engine.StateOf(id)
		return state == "suspended"
	}, awaitTimeout, pollInterval)

	again := newFakeConn()
	result := make(chan error, 1)
	go func() { result <- engine.Attach(context.Background(), id, again, again) }()
	again.awaitOutput(t, "before-suspend")
	require.NoError(t, again.Close())
	require.NoError(t, <-result)
}

func BenchmarkEngine_AttachStreamsOutput(b *testing.B) {
	for b.Loop() {
		benchmarkStream(b)
	}
}

func benchmarkStream(
	b *testing.B,
) {
	b.Helper()
	engine := newEngine(b)
	id, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, b.TempDir(),
		[]string{"/bin/sh", "-c", "read go; i=0; while [ $i -lt 2000 ]; do echo bench-line-$i; i=$((i+1)); done"},
		os.Environ(), nil,
	)
	if err != nil {
		b.Fatal(err)
	}
	conn := newFakeConn()
	go func() { _ = engine.Attach(context.Background(), id, conn, conn) }()
	conn.inbox <- []byte(`{"data":"\n"}`)
	for frame := range conn.frames {
		if frame.kind == websocket.TextMessage {
			break
		}
	}
	_ = conn.Close()
}

func TestFrameCoalescer_DeliversLargeOutputThenExit(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(),
		[]string{"/bin/sh", "-c", "read go; i=0; while [ $i -lt 200 ]; do echo line-$i; i=$((i+1)); done; true"},
		os.Environ(), nil,
	)
	require.NoError(t, err)
	conn := newFakeConn()
	attached := make(chan error, 1)
	go func() { attached <- engine.Attach(context.Background(), id, conn, conn) }()

	conn.send(t, map[string]any{"data": "\n"})

	var seen strings.Builder
	exit := conn.awaitFrame(t, func(frame receivedFrame) bool {
		seen.Write(frame.data)
		return frame.kind == websocket.TextMessage
	})
	assert.JSONEq(t, `{"type":"exit","code":0}`, string(exit.data))
	assert.Contains(t, seen.String(), "line-0")
	assert.Contains(t, seen.String(), "line-199")
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
}

func TestWrappedEmitter_StreamsDiffsAfterTheSnapshot(t *testing.T) {
	engine := newEngine(t)
	_, conn, _ := startShell(t, engine)

	conn.send(t, map[string]any{"data": "echo one-$((1+0))\n"})
	conn.awaitOutput(t, "one-1")
	conn.send(t, map[string]any{"data": "echo two-$((1+1))\n"})
	conn.awaitOutput(t, "two-2")

	assert.Len(t, engine.ListSessions(), 1)
}

func TestWrappedModel_ExposesScreenStateAndText(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(),
		[]string{"/bin/sh", "-c", "printf 'row-one\\nrow-two'; cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		state, stateErr := engine.ScreenState(id)
		return stateErr == nil && strings.Contains(state.Text, "row-two")
	}, awaitTimeout, pollInterval)

	state, err := engine.ScreenState(id)
	require.NoError(t, err)
	assert.Contains(t, state.Text, "row-one")
	assert.Equal(t, 1, state.CursorRow)
}

func TestWrappedSerializer_SnapshotCarriesTheScreen(t *testing.T) {
	engine := newEngine(t)
	id, first, attached := startShell(t, engine)
	first.send(t, map[string]any{"data": "echo persisted-$((9+1))\n"})
	first.awaitOutput(t, "persisted-10")
	require.NoError(t, first.Close())
	require.NoError(t, <-attached)

	second := newFakeConn()
	result := make(chan error, 1)
	go func() { result <- engine.Attach(context.Background(), id, second, second) }()

	second.awaitOutput(t, "persisted-10")
	require.NoError(t, second.Close())
	require.NoError(t, <-result)
	assert.True(t, engine.SessionExists(context.Background(), id))
}

func TestRenderer_FramesAreBinaryAndTagged(t *testing.T) {
	engine := newEngine(t)
	_, conn, _ := startShell(t, engine)
	conn.send(t, map[string]any{"data": "echo tagged-$((1+1))\n"})

	frame := conn.awaitFrame(t, func(frame receivedFrame) bool { return len(frame.data) > 0 })

	assert.Equal(t, websocket.BinaryMessage, frame.kind)
	assert.Contains(t, []byte{outputframe.TagOutput, outputframe.TagSnapshot}, frame.data[0])
}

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
				context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), tt.argv, os.Environ(), nil,
			)

			require.ErrorIs(t, err, tt.wantErr)
			require.ErrorIs(t, err, terminalport.ErrCommandNotFound)
			assert.Empty(t, engine.ListSessions())
		})
	}
}

func TestEngine_CreateCommandRejectsEmptyArgv(t *testing.T) {
	engine := newEngine(t)

	_, err := engine.CreateCommand(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), nil, os.Environ(), nil)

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

func TestEngine_CreateCommandListsTheSessionUnderItsOwner(t *testing.T) {
	engine := newEngine(t)
	owner := domainterminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1"}
	ofThread, err := engine.CreateCommand(context.Background(), owner, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
	require.NoError(t, err)
	ofSpace, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	assert.Equal(t, []string{ofThread}, engine.ListSessionsForThread("thread-1"))
	assert.Equal(t, []string{ofSpace}, engine.ListSessionsForSpace(spaceFixtureID))
}

func TestEngine_CreateAfterShutdownIsRefused(t *testing.T) {
	engine := newEngine(t)
	engine.Shutdown(context.Background())

	_, shellErr := engine.Create(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	_, commandErr := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{trueProgram(t)}, os.Environ(), nil,
	)

	require.ErrorIs(t, shellErr, terminal.ErrShuttingDown)
	require.ErrorIs(t, commandErr, terminal.ErrShuttingDown)
}

func seedRow(
	t *testing.T,
	r *rig,
	row sessionrow.Row,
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
	rows []sessionrow.Row,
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
	command, err := first.engine.CreateCommand(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, cwd, []string{"/bin/cat"}, os.Environ(), nil)
	require.NoError(t, err)
	first.engine.Shutdown(context.Background())

	second := newRigOn(t, first.home, first.rows, terminal.DefaultLimits())
	require.NoError(t, second.engine.RestorePersisted(context.Background(), noOwnerAbsent))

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
		rows         []sessionrow.Row
		wantRestored []string
		wantGone     []string
	}{
		{
			name:        "newest rows win the session cap",
			maxSessions: 1,
			rows: []sessionrow.Row{
				{ID: "older", ThreadID: "thread-a", SpaceID: spaceFixtureID, LastActiveAt: base},
				{ID: "newer", ThreadID: "thread-b", SpaceID: spaceFixtureID, LastActiveAt: base.Add(time.Hour)},
			},
			wantRestored: []string{"newer"},
			wantGone:     []string{"older"},
		},
		{
			name:        "the id decides between rows used at the same time",
			maxSessions: 1,
			rows: []sessionrow.Row{
				{ID: "second", ThreadID: "thread-a", SpaceID: spaceFixtureID, LastActiveAt: base},
				{ID: "first", ThreadID: "thread-b", SpaceID: spaceFixtureID, LastActiveAt: base},
			},
			wantRestored: []string{"first"},
			wantGone:     []string{"second"},
		},
		{
			name:        "rows without an owner are dropped",
			maxSessions: 10,
			rows: []sessionrow.Row{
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

			require.NoError(t, r.engine.RestorePersisted(context.Background(), noOwnerAbsent))

			assertRestored(t, r, tt.wantRestored)
			assertEvicted(t, r, tt.wantGone)
		})
	}
}

func TestEngine_RestoredSessionFallsBackWhenItsDirectoryIsGone(t *testing.T) {
	r := newRig(t)
	pinShell(t)
	seedRow(t, r, sessionrow.Row{
		ID:           "vanished",
		ThreadID:     threadOwner().ThreadID,
		SpaceID:      spaceFixtureID,
		CWD:          filepath.Join(t.TempDir(), "removed"),
		Shell:        "/bin/sh",
		State:        "suspended",
		LastActiveAt: r.clock.Now(),
	}, "")
	require.NoError(t, r.engine.RestorePersisted(context.Background(), noOwnerAbsent))

	conn, attached := attachTo(t, r.engine, "vanished")

	conn.awaitOutput(t, "previous directory unavailable")
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
}

func TestEngine_RestorePersistedReportsListFailure(t *testing.T) {
	r := newRig(t)
	r.rows.fail()

	require.ErrorIs(t, r.engine.RestorePersisted(context.Background(), noOwnerAbsent), errStoreDown)
}

func TestEngine_FailedBirthReleasesTheReapTracker(t *testing.T) {
	engine := newEngine(t)
	_, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"crowbar-no-such-binary"}, os.Environ(), nil,
	)
	require.Error(t, err)

	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
}

func TestEngine_CommandSessionsAreNeverPersisted(t *testing.T) {
	r := newRig(t)
	id, err := r.engine.CreateCommand(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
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
		domainterminal.Owner{SpaceID: spaceFixtureID},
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

func defaultLocale() string {
	if runtime.GOOS == "darwin" {
		return "en_US.UTF-8"
	}
	return "C.UTF-8"
}

func TestCreateCommand_DefaultsLocaleOnlyWhenAbsent(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{name: "absent", env: []string{"PATH=" + os.Getenv("PATH")}, want: "L=" + defaultLocale()},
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

func kill(
	ctx context.Context,
	engine *terminal.Engine,
	id string,
) error {
	return engine.Kill(ctx, id)
}

func terminate(
	ctx context.Context,
	engine *terminal.Engine,
	id string,
) error {
	return engine.TerminateGraceful(ctx, id)
}

func TestEngine_EndingASession(t *testing.T) {
	tests := []struct {
		name string
		end  func(ctx context.Context, engine *terminal.Engine, id string) error
	}{
		{name: "kill", end: kill},
		{name: "terminate", end: terminate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			id, err := engine.Create(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
			require.NoError(t, err)

			require.NoError(t, tt.end(context.Background(), engine, id))

			assert.False(t, engine.SessionExists(context.Background(), id))
			assert.Empty(t, engine.ListSessionsForSpace(spaceFixtureID))
			require.ErrorIs(t, tt.end(context.Background(), engine, id), terminal.ErrSessionNotFound)
		})
	}
}

func TestEngine_KillReportsExitToCommandOwner(t *testing.T) {
	engine := newEngine(t)
	reports := make(chan exitReport, 1)
	id, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		exitCollector(reports),
	)
	require.NoError(t, err)

	require.NoError(t, engine.Kill(context.Background(), id))

	<-reports
}

func TestEngine_SuspendIgnoresCommandSessions(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil,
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
	id, err := engine.Create(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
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
	_, err := engine.Create(ctx, domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	require.NoError(t, err)
	reports := make(chan exitReport, 1)
	_, err = engine.CreateCommand(
		ctx, domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		exitCollector(reports),
	)
	require.NoError(t, err)

	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
	assert.Len(t, reports, 1)
}

func stateOfSession(
	engine *terminal.Engine,
	id string,
) string {
	state, _ := engine.StateOf(id)
	return state
}

func TestEngine_MaintenanceFlushesLiveScreens(t *testing.T) {
	r := newRig(t)
	id := readyShell(t, r, threadOwner(), t.TempDir())
	require.False(t, r.hasScrollback(threadOwner(), id))

	r.maintain()

	row := r.row(t, id)
	require.NotNil(t, row)
	assert.Equal(t, "detached", row.State)
	assert.True(t, r.hasScrollback(threadOwner(), id))
}

func TestEngine_MaintenanceSuspendsOldestIdleBeyondSoftLimit(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.SoftPerOwner = 2
	r := newRigLimited(t, limits)
	crowded := make([]string, 4)
	for i := range crowded {
		crowded[i] = readyShell(t, r, threadOwner(), t.TempDir())
		touch(t, r, crowded[i])
	}
	other := readyShell(t, r, domainterminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-2"}, t.TempDir())

	r.maintain()

	assert.Equal(t, "suspended", stateOfSession(r.engine, crowded[0]))
	assert.Equal(t, "suspended", stateOfSession(r.engine, crowded[1]))
	assert.Equal(t, "detached", stateOfSession(r.engine, crowded[2]))
	assert.Equal(t, "detached", stateOfSession(r.engine, crowded[3]))
	assert.Equal(t, "detached", stateOfSession(r.engine, other))
	assert.Equal(t, "suspended", r.row(t, crowded[0]).State)
}

func TestEngine_MaintenanceNeverSuspendsRunningSessionsAtSoftLimit(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.SoftPerOwner = 1
	r := newRigLimited(t, limits)
	running := runningShell(t, r, threadOwner())
	touch(t, r, running)
	idle := readyShell(t, r, threadOwner(), t.TempDir())
	touch(t, r, idle)

	r.maintain()

	assert.Equal(t, "suspended", stateOfSession(r.engine, idle))
	assert.Equal(t, "detached", stateOfSession(r.engine, running))
}

func TestEngine_MaintenanceForceSuspendsBeyondTheSessionCeiling(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.MaxSessions = 1
	r := newRigLimited(t, limits)
	oldest := runningShell(t, r, threadOwner())
	touch(t, r, oldest)
	newest := runningShell(t, r, threadOwner())
	touch(t, r, newest)

	r.maintain()

	assert.False(t, r.engine.SessionExists(context.Background(), oldest))
	assert.Nil(t, r.row(t, oldest))
	assert.Equal(t, "suspended", stateOfSession(r.engine, newest))
	saved, err := os.ReadFile(r.scrollbackPath(threadOwner(), newest))
	require.NoError(t, err)
	assert.Contains(t, string(saved), "suspended to free resources")
}

func TestEngine_MaintenanceNeverSuspendsCommandSessions(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.SoftPerOwner = 0
	limits.MaxSessions = 1
	r := newRigLimited(t, limits)
	ids := make([]string, 2)
	for i := range ids {
		id, err := r.engine.CreateCommand(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
		require.NoError(t, err)
		ids[i] = id
	}

	r.maintain()

	for _, id := range ids {
		assert.Equal(t, "detached", stateOfSession(r.engine, id))
		assert.Nil(t, r.row(t, id))
	}
}

func TestEngine_ShutdownStopsMaintenance(t *testing.T) {
	r := newRig(t)

	r.engine.Shutdown(context.Background())

	select {
	case r.ticks <- r.clock.Now():
		assert.Fail(t, "maintenance still receives ticks after shutdown")
	default:
	}
}

func TestEngine_ShutdownPersistsShellsAndDropsCommands(t *testing.T) {
	r := newRig(t)
	shell := readyShell(t, r, threadOwner(), t.TempDir())
	require.NoError(t, r.engine.Write(context.Background(), shell, []byte("echo parked-marker\n")))
	awaitScreen(t, r.engine, shell, "parked-marker")
	command, err := r.engine.CreateCommand(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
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
				_, err := engine.CreateCommand(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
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

func TestEngine_ShutdownWaitsForEveryReaper(t *testing.T) {
	engine := newEngine(t)
	exited := make(chan struct{})
	_, err := engine.CreateCommand(
		context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		closeOnExit(exited),
	)
	require.NoError(t, err)

	engine.Shutdown(context.Background())

	select {
	case <-exited:
	default:
		assert.Fail(t, "shutdown returned before the exit callback ran")
	}
}

func TestEngine_ShutdownIsRepeatable(t *testing.T) {
	engine := newEngine(t)

	engine.Shutdown(context.Background())
	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
}

func threadOwner() domainterminal.Owner {
	return domainterminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1"}
}

func spaceOwner() domainterminal.Owner {
	return domainterminal.Owner{SpaceID: spaceFixtureID}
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

func TestEngine_EndedSessionsDiscardTheirPersistedState(t *testing.T) {
	tests := []struct {
		name string
		end  func(t *testing.T, r *rig, id string)
	}{
		{name: "kill", end: endByKill},
		{name: "shell exit", end: endByShellExit},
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

func noOwnerAbsent(
	context.Context,
	domainterminal.Owner,
) bool {
	return false
}

func TestEngine_RestorePersistedDropsASessionWhoseOwnerIsGone(t *testing.T) {
	r := newRig(t)
	seedRow(t, r, sessionrow.Row{ID: "orphan", ThreadID: "gone", SpaceID: spaceFixtureID}, "")

	require.NoError(t, r.engine.RestorePersisted(context.Background(), everyOwnerAbsent))

	assertEvicted(t, r, []string{"orphan"})
}

func everyOwnerAbsent(
	context.Context,
	domainterminal.Owner,
) bool {
	return true
}

func TestEngine_ASessionIsStoredAsSoonAsItIsCreated(t *testing.T) {
	r := newRig(t)

	id := readyShell(t, r, threadOwner(), t.TempDir())

	row := r.row(t, id)
	require.NotNil(t, row)
	assert.False(t, row.LastActiveAt.IsZero())
}

func trueProgram(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("true")
	require.NoError(t, err)
	return path
}

func TestEngine_AShellThatEndsAtOnceLeavesNoStoredSession(t *testing.T) {
	r := newRig(t)
	t.Setenv("SHELL", trueProgram(t))
	var listedAtFirstWrite []string
	var once sync.Once
	r.rows.saving = func() {
		once.Do(func() { listedAtFirstWrite = r.engine.ListSessions() })
	}

	id, err := r.engine.Create(context.Background(), threadOwner(), t.TempDir(), "")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return !r.engine.SessionExists(context.Background(), id)
	}, awaitTimeout, pollInterval)
	r.engine.Shutdown(context.Background())
	assert.Empty(t, listedAtFirstWrite, "written after its reaper could already discard it")
	assert.Nil(t, r.row(t, id))
}
