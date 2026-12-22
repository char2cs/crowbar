package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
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
		terminal.Owner{SpaceID: spaceFixtureID},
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
	id, err := engine.Create(context.Background(), terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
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
		context.Background(), spaceFixtureID, b.TempDir(),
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
		context.Background(), spaceFixtureID, t.TempDir(),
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
		context.Background(), spaceFixtureID, t.TempDir(),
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
	assert.Contains(t, []byte{terminal.FrameOutput, terminal.FrameSnapshot}, frame.data[0])
}
