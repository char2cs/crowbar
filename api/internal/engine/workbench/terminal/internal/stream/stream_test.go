package stream_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/stream"
)

const awaitTimeout = 20 * time.Second

var errRestore = errors.New("restore failed")

type fakeConn struct {
	frames chan frameOut
	inbox  chan []byte
	closed chan struct{}
	once   sync.Once
}

type frameOut struct {
	kind int
	data []byte
}

func newFakeConn() *fakeConn {
	return &fakeConn{
		frames: make(chan frameOut, 1024),
		inbox:  make(chan []byte, 1024),
		closed: make(chan struct{}),
	}
}

func (c *fakeConn) WriteMessage(
	messageType int,
	data []byte,
) error {
	select {
	case c.frames <- frameOut{kind: messageType, data: append([]byte(nil), data...)}:
		return nil
	case <-c.closed:
		return os.ErrClosed
	}
}

func (c *fakeConn) SetWriteDeadline(
	_ time.Time,
) error {
	return nil
}

func (c *fakeConn) Close() error {
	c.once.Do(func() { close(c.closed) })
	return nil
}

func (c *fakeConn) ReadMessage() (
	messageType int,
	payload []byte,
	err error,
) {
	select {
	case payload = <-c.inbox:
		return websocket.TextMessage, payload, nil
	case <-c.closed:
		return 0, nil, os.ErrClosed
	}
}

func (c *fakeConn) send(
	t *testing.T,
	message map[string]any,
) {
	t.Helper()
	encoded, err := json.Marshal(message)
	require.NoError(t, err)
	c.inbox <- encoded
}

func (c *fakeConn) awaitFrame(
	t *testing.T,
	match func(frame frameOut) bool,
) frameOut {
	t.Helper()
	deadline := time.After(awaitTimeout)
	for {
		frame, ok := c.receive(deadline)
		require.True(t, ok, "timed out waiting for a frame")
		if match(frame) {
			return frame
		}
	}
}

func (c *fakeConn) receive(
	deadline <-chan time.Time,
) (
	frame frameOut,
	ok bool,
) {
	select {
	case frame = <-c.frames:
		return frame, true
	case <-deadline:
		return frameOut{}, false
	}
}

func (c *fakeConn) awaitOutput(
	t *testing.T,
	want string,
) {
	t.Helper()
	var seen strings.Builder
	deadline := time.After(awaitTimeout)
	for !strings.Contains(seen.String(), want) {
		select {
		case frame := <-c.frames:
			seen.Write(frame.data)
		case <-deadline:
			require.FailNow(t, "timed out waiting for output "+want)
		}
	}
}

type fakeRestorer struct {
	err error
}

func (f fakeRestorer) Restore(
	_ context.Context,
	_ *entry.Entry,
) (
	[]func(),
	error,
) {
	return nil, f.err
}

type fakeDetacher struct {
	detached chan struct{}
}

func (f fakeDetacher) OnDetach(
	_ context.Context,
	_ *entry.Entry,
	_ *session.Session,
) {
	close(f.detached)
}

type fakeThemer struct {
	set chan palette.Theme
}

func (f fakeThemer) Set(
	_ context.Context,
	theme palette.Theme,
) error {
	f.set <- theme
	return nil
}

type rig struct {
	reg      *lifecycle.Registry
	stream   *stream.Stream
	detacher fakeDetacher
	themer   fakeThemer
}

func newRig(
	restorer fakeRestorer,
) *rig {
	reg := lifecycle.NewRegistry()
	detacher := fakeDetacher{detached: make(chan struct{})}
	themer := fakeThemer{set: make(chan palette.Theme, 1)}
	return &rig{reg: reg, stream: stream.New(reg, restorer, detacher, themer), detacher: detacher, themer: themer}
}

func (r *rig) shell(
	t *testing.T,
	state entry.State,
) (
	ent *entry.Entry,
) {
	t.Helper()
	s, err := session.New(renderer.New(), "e", "/bin/sh", t.TempDir(), "", spec.Pty(), 80, 24, 100)
	require.NoError(t, err)
	t.Cleanup(s.Kill)
	ent = &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}, State: state}
	ent.Sess.Store(s)
	r.reg.Register(ent)
	return ent
}

func (r *rig) attach(
	conn *fakeConn,
) (
	attached chan error,
) {
	attached = make(chan error, 1)
	go func() { attached <- r.stream.Attach(context.Background(), "e", conn, conn) }()
	return attached
}

func TestStream_AttachRefusals(t *testing.T) {
	tests := []struct {
		name    string
		state   entry.State
		id      string
		restore error
		wantErr error
	}{
		{name: "an unknown session", state: entry.Live, id: "missing", wantErr: terminal.ErrSessionNotFound},
		{name: "an exited session", state: entry.Exited, id: "e", wantErr: terminal.ErrSessionNotFound},
		{name: "a suspended session that cannot be restored", state: entry.Suspended, id: "e", restore: errRestore, wantErr: errRestore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(fakeRestorer{err: tt.restore})
			r.shell(t, tt.state)
			conn := newFakeConn()

			err := r.stream.Attach(context.Background(), tt.id, conn, conn)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestStream_AttachRelaysInput(t *testing.T) {
	tests := []struct {
		name     string
		messages []map[string]any
		want     string
	}{
		{name: "keystrokes", messages: []map[string]any{{"data": "echo typed-$((6*7))\n"}}, want: "typed-42"},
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
			r := newRig(fakeRestorer{})
			r.shell(t, entry.Live)
			conn := newFakeConn()
			attached := r.attach(conn)

			conn.sendAll(t, tt.messages)

			conn.awaitOutput(t, tt.want)
			require.NoError(t, conn.Close())
			require.NoError(t, <-attached)
			<-r.detacher.detached
		})
	}
}

func TestStream_AttachIgnoresMalformedMessages(t *testing.T) {
	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{name: "not json", raw: []byte("not json"), want: "alive-7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(fakeRestorer{})
			r.shell(t, entry.Live)
			conn := newFakeConn()
			attached := r.attach(conn)

			conn.inbox <- tt.raw
			conn.send(t, map[string]any{"data": "echo alive-$((3+4))\n"})

			conn.awaitOutput(t, tt.want)
			require.NoError(t, conn.Close())
			require.NoError(t, <-attached)
		})
	}
}

func TestStream_AttachAppliesThemeMessages(t *testing.T) {
	tests := []struct {
		name    string
		message map[string]any
		want    palette.Theme
	}{
		{
			name:    "a dark host theme is forwarded",
			message: map[string]any{"type": "theme", "bg": "#101010", "fg": "#eeeeee", "dark": true},
			want:    palette.Theme{Background: "#101010", Foreground: "#eeeeee"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(fakeRestorer{})
			r.shell(t, entry.Live)
			conn := newFakeConn()
			attached := r.attach(conn)

			conn.send(t, tt.message)

			assert.Equal(t, tt.want, awaitTheme(t, &r.themer))
			require.NoError(t, conn.Close())
			require.NoError(t, <-attached)
		})
	}
}

func TestStream_AttachDeliversTheExitFrame(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantCode int
	}{
		{name: "the shell exits with a status", input: "exit 7\n", wantCode: 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(fakeRestorer{})
			r.shell(t, entry.Live)
			conn := newFakeConn()
			attached := r.attach(conn)

			conn.send(t, map[string]any{"data": tt.input})

			frame := conn.awaitFrame(t, isTextFrame)
			var message struct {
				Type string `json:"type"`
				Code int    `json:"code"`
			}
			require.NoError(t, json.Unmarshal(frame.data, &message))
			assert.Equal(t, "exit", message.Type)
			assert.Equal(t, tt.wantCode, message.Code)
			require.NoError(t, conn.Close())
			require.NoError(t, <-attached)
		})
	}
}

func (c *fakeConn) sendAll(
	t *testing.T,
	messages []map[string]any,
) {
	t.Helper()
	for _, message := range messages {
		c.send(t, message)
	}
}

func awaitTheme(
	t *testing.T,
	themer *fakeThemer,
) (
	got palette.Theme,
) {
	t.Helper()
	select {
	case got = <-themer.set:
		return got
	case <-time.After(awaitTimeout):
		require.FailNow(t, "the theme never reached the themer")
		return got
	}
}

func isTextFrame(
	frame frameOut,
) bool {
	return frame.kind == websocket.TextMessage
}
