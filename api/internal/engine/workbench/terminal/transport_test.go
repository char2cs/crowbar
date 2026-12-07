package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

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
