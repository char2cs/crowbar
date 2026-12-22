package transport_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errPeerGone = errors.New("peer gone")

type fakeSocket struct {
	in       chan json.RawMessage
	readErr  chan error
	out      chan []byte
	started  chan struct{}
	writeErr error
	closed   chan struct{}
	code     chan int
}

func newFakeSocket() *fakeSocket {
	return &fakeSocket{
		in:      make(chan json.RawMessage),
		readErr: make(chan error),
		out:     make(chan []byte),
		started: make(chan struct{}, 1),
		closed:  make(chan struct{}),
		code:    make(chan int, 1),
	}
}

func (f *fakeSocket) ReadJSON(
	v any,
) error {
	select {
	case raw := <-f.in:
		return json.Unmarshal(raw, v)
	case err := <-f.readErr:
		return err
	case <-f.closed:
		return errPeerGone
	}
}

func (f *fakeSocket) WriteJSON(
	v any,
) error {
	if f.writeErr != nil {
		return f.writeErr
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	select {
	case f.started <- struct{}{}:
	default:
	}
	select {
	case f.out <- raw:
		return nil
	case <-f.closed:
		return errPeerGone
	}
}

func (f *fakeSocket) CloseWith(
	code int,
	_ string,
) error {
	f.code <- code
	close(f.closed)
	return nil
}

func (f *fakeSocket) request(
	tb testing.TB,
	req wire.Request,
) {
	tb.Helper()
	raw, err := json.Marshal(req)
	require.NoError(tb, err)
	select {
	case f.in <- raw:
	case <-f.closed:
		require.FailNow(tb, "closed before the request")
	}
}

func (f *fakeSocket) frame(
	tb testing.TB,
) (
	frame wire.Frame,
) {
	tb.Helper()
	require.NoError(tb, json.Unmarshal(<-f.out, &frame))
	return frame
}

type fakeSession struct {
	conn  *connection.Link
	subs  chan wire.Request
	unsub chan string
	shut  chan struct{}
}

func (s *fakeSession) Sub(
	_ context.Context,
	req wire.Request,
) {
	s.subs <- req
	s.conn.Push(wire.Synced(req.Scope))
}

func (s *fakeSession) Unsub(
	scope string,
) {
	s.unsub <- scope
}

func (s *fakeSession) Close() {
	close(s.shut)
}

type fakeHub struct {
	err     error
	opening []wire.Frame
	conn    chan *connection.Link
	session *fakeSession
}

func newFakeHub() *fakeHub {
	return &fakeHub{
		opening: []wire.Frame{wire.Ready("e1")},
		conn:    make(chan *connection.Link, 1),
		session: &fakeSession{
			subs:  make(chan wire.Request, 8),
			unsub: make(chan string, 8),
			shut:  make(chan struct{}),
		},
	}
}

func (h *fakeHub) Open(
	c *connection.Link,
) (
	transport.Session,
	error,
) {
	if h.err != nil {
		return nil, h.err
	}
	h.session.conn = c
	h.conn <- c
	for _, f := range h.opening {
		c.Push(f)
	}
	return h.session, nil
}

func served(
	ctx context.Context,
	socket *fakeSocket,
	hub *fakeHub,
) (
	done <-chan error,
) {
	result := make(chan error, 1)
	go func() { result <- transport.Serve(ctx, socket, hub) }()
	return result
}

func TestServe_ReadyThenSubscribedScopeThenUnsub(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := served(ctx, socket, hub)

	assert.Equal(t, wire.Ready("e1"), socket.frame(t))
	socket.request(t, wire.Request{Op: wire.OpSub, Scope: "projects"})
	assert.Equal(t, wire.Synced("projects"), socket.frame(t))
	assert.Equal(t, "projects", (<-hub.session.subs).Scope)
	socket.request(t, wire.Request{Op: wire.OpUnsub, Scope: "projects"})
	assert.Equal(t, "projects", <-hub.session.unsub)

	cancel()
	require.Error(t, <-done)
	<-hub.session.shut
	assert.Equal(t, connection.CloseGoingAway, <-socket.code)
}

func TestServe_AnUnknownOpAnswersWithAnErrorFrame(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	done := served(t.Context(), socket, hub)
	socket.frame(t)

	socket.request(t, wire.Request{Op: "gossip", Scope: "projects"})
	frame := socket.frame(t)

	assert.Equal(t, wire.FrameError, frame.T)
	assert.Equal(t, problem.InvalidArgument, frame.Problem.Code)
	socket.readErr <- errPeerGone
	require.ErrorIs(t, <-done, errPeerGone)
}

func TestServe_EndsTheConnectionWhenReadingFails(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code int
	}{
		{"peer gone", errPeerGone, connection.CloseGoingAway},
		{"not json", &json.SyntaxError{}, connection.CloseUnsupportedData},
		{"wrong shape", &json.UnmarshalTypeError{}, connection.CloseUnsupportedData},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			socket, hub := newFakeSocket(), newFakeHub()
			done := served(t.Context(), socket, hub)
			socket.frame(t)

			socket.readErr <- tt.err

			require.ErrorIs(t, <-done, tt.err)
			assert.Equal(t, tt.code, <-socket.code)
		})
	}
}

func TestServe_AClosedHubRefusesTheConnection(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.err = problem.ErrUnavailable

	err := <-served(t.Context(), socket, hub)

	require.ErrorIs(t, err, problem.ErrUnavailable)
}

func TestServe_AFailedWriteEndsTheConnection(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	socket.writeErr = errPeerGone

	err := <-served(t.Context(), socket, hub)

	require.ErrorIs(t, err, errPeerGone)
	assert.Equal(t, connection.CloseGoingAway, <-socket.code)
}

func TestServe_WritesEveryFrameKindWithTheGoldenJSON(t *testing.T) {
	golden, err := os.ReadFile("../../../../domain/event/wire/testdata/frames.json")
	require.NoError(t, err)
	var frames []wire.Frame
	require.NoError(t, json.Unmarshal(golden, &frames))
	var want []json.RawMessage
	require.NoError(t, json.Unmarshal(golden, &want))
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = frames

	done := served(t.Context(), socket, hub)

	for _, w := range want {
		assert.JSONEq(t, string(w), string(<-socket.out))
	}
	socket.readErr <- errPeerGone
	require.Error(t, <-done)
}

func TestServe_LeavesNoGoroutineBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		socket, hub := newFakeSocket(), newFakeHub()
		ctx, cancel := context.WithCancel(t.Context())
		done := served(ctx, socket, hub)
		socket.frame(t)
		socket.request(t, wire.Request{Op: wire.OpSub, Scope: "projects"})
		socket.frame(t)

		cancel()

		require.Error(t, <-done)
	})
}

func (f *fakeSocket) discard() {
	for {
		select {
		case <-f.out:
		case <-f.closed:
			return
		}
	}
}

func fuzzRequest(
	t *testing.T,
	raw []byte,
) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		socket, hub := newFakeSocket(), newFakeHub()
		done := served(t.Context(), socket, hub)
		socket.frame(t)
		drained := make(chan struct{})
		go func() {
			defer close(drained)
			socket.discard()
		}()

		socket.in <- raw
		select {
		case socket.readErr <- errPeerGone:
		case <-socket.closed:
		}

		require.Error(t, <-done)
		<-drained
	})
}

func FuzzServe_ArbitraryRequestBytes(f *testing.F) {
	f.Add([]byte(`{"op":"sub","scope":"projects"}`))
	f.Add([]byte(`{"op":"unsub","scope":"chat:c1","since":3}`))
	f.Add([]byte(`{"op":"gossip"}`))
	f.Add([]byte(`[1,2,3]`))
	f.Add([]byte(`{"op":`))
	f.Fuzz(func(
		t *testing.T,
		raw []byte,
	) {
		fuzzRequest(t, raw)
	})
}
