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

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/env"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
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
		select {
		case frame := <-c.frames:
			if match(frame) {
				return frame
			}
		case <-deadline:
			require.FailNow(t, "timed out waiting for a frame")
		}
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
	reg      *registry.Registry
	stream   *stream.Stream
	detacher fakeDetacher
	themer   fakeThemer
}

func newRig(
	restorer fakeRestorer,
) *rig {
	reg := registry.New()
	detacher := fakeDetacher{detached: make(chan struct{})}
	themer := fakeThemer{set: make(chan palette.Theme, 1)}
	return &rig{reg: reg, stream: stream.New(reg, restorer, detacher, themer), detacher: detacher, themer: themer}
}

func (r *rig) shell(
	t *testing.T,
	state entry.State,
) *entry.Entry {
	t.Helper()
	s, err := session.New(renderer.New(), "e", "/bin/sh", t.TempDir(), "", env.Pty(), 80, 24, 100)
	require.NoError(t, err)
	t.Cleanup(s.Kill)
	ent := &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}, State: state}
	ent.Sess.Store(s)
	r.reg.Register(ent)
	return ent
}

func (r *rig) attach(
	conn *fakeConn,
) <-chan error {
	attached := make(chan error, 1)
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
		{name: "an unknown session", state: entry.Live, id: "missing", wantErr: domain.ErrTerminalSessionNotFound},
		{name: "an exited session", state: entry.Exited, id: "e", wantErr: domain.ErrTerminalSessionNotFound},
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

			for _, message := range tt.messages {
				conn.send(t, message)
			}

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

			select {
			case got := <-r.themer.set:
				assert.Equal(t, tt.want, got)
			case <-time.After(awaitTimeout):
				require.FailNow(t, "the theme never reached the themer")
			}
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

			frame := conn.awaitFrame(t, func(frame frameOut) bool { return frame.kind == websocket.TextMessage })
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
