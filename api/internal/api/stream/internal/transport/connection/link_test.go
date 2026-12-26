package connection_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func blockedConnection(
	t *testing.T,
) (
	*connection.Link,
	*fakeSocket,
) {
	t.Helper()
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	link := <-hub.conn
	t.Cleanup(func() {
		link.Close(connection.CloseGoingAway, "")
		<-done
	})
	link.Push(wire.Synced("head"))
	<-socket.started
	return link, socket
}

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

func (f *fakeSocket) frame(
	tb testing.TB,
) (
	frame wire.Frame,
) {
	tb.Helper()
	require.NoError(tb, json.Unmarshal(<-f.out, &frame))
	return frame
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

var errPeerGone = errors.New("peer gone")

type fakeSession struct {
	conn  *connection.Link
	subs  chan wire.Request
	unsub chan string
	shut  chan struct{}
}

type fakeHub struct {
	err     error
	opening []wire.Frame
	conn    chan *connection.Link
	session *fakeSession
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

func TestConnection_PurgeDropsOnlyTheNamedScope(t *testing.T) {
	link, socket := blockedConnection(t)
	for _, scope := range []string{"a", "b", "a", "c"} {
		link.Push(wire.Synced(scope))
	}

	link.Purge("a")

	var got []string
	for range 3 {
		got = append(got, socket.frame(t).Scope)
	}
	assert.Equal(t, []string{"head", "b", "c"}, got)
}

func TestConnection_LiveFramesAreRefusedPastTheQueueSize(t *testing.T) {
	link, _ := blockedConnection(t)
	for i := range wire.QueueSize {
		require.True(t, link.PushLive(wire.Synced("live")), "frame %d", i)
	}

	assert.False(t, link.PushLive(wire.Synced("live")))
	assert.True(t, link.Push(wire.Synced("control")))
}

func TestConnection_NoFrameIsAcceptedPastTheHardQueueSize(t *testing.T) {
	link, _ := blockedConnection(t)
	for i := range wire.HardQueueSize {
		require.True(t, link.Push(wire.Synced("x")), "frame %d", i)
	}

	assert.False(t, link.Push(wire.Synced("x")))
}

func TestConnection_PurgeFreesTheLiveBudget(t *testing.T) {
	link, _ := blockedConnection(t)
	for range wire.QueueSize {
		link.PushLive(wire.Synced("live"))
	}

	link.Purge("live")

	assert.True(t, link.PushLive(wire.Synced("live")))
}

func TestConnection_AwaitWaitsForRoomInTheQueue(t *testing.T) {
	link, socket := blockedConnection(t)
	for range wire.QueueSize {
		link.Push(wire.Synced("x"))
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	assert.False(t, link.Await(cancelled))

	ready := make(chan bool, 1)
	go func() { ready <- link.Await(t.Context()) }()
	socket.frame(t)

	assert.True(t, <-ready)
}

func TestConnection_AwaitGivesUpOnceTheConnectionEnds(t *testing.T) {
	link, _ := blockedConnection(t)
	for range wire.QueueSize {
		link.Push(wire.Synced("x"))
	}
	ready := make(chan bool, 1)
	go func() { ready <- link.Await(t.Context()) }()

	link.Close(connection.CloseGoingAway, "")

	assert.False(t, <-ready)
}

func TestConnection_ASyncedFrameEndsTheSnapshotClaim(t *testing.T) {
	tests := []struct {
		name  string
		setup func(c *connection.Link)
		want  bool
	}{
		{"unclaimed scope", func(*connection.Link) {}, true},
		{"begun snapshot", func(c *connection.Link) { c.BeginSnapshot("projects") }, false},
		{"claimed snapshot", func(c *connection.Link) { c.ClaimSnapshot("projects") }, false},
		{"ended snapshot", func(c *connection.Link) {
			c.BeginSnapshot("projects")
			c.EndSnapshot("projects")
		}, true},
		{"purged snapshot", func(c *connection.Link) {
			c.BeginSnapshot("projects")
			c.Purge("projects")
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link, _ := blockedConnection(t)
			tt.setup(link)

			assert.Equal(t, tt.want, link.ClaimSnapshot("projects"))
		})
	}
}

func TestConnection_DeliveringSyncedReleasesTheSnapshot(t *testing.T) {
	link, socket := blockedConnection(t)
	link.BeginSnapshot("projects")
	link.Push(wire.Synced("projects"))
	socket.frame(t)
	socket.frame(t)

	assert.True(t, link.ClaimSnapshot("projects"))
}

func TestConnection_ClosingStopsDeliveryAndKeepsAcceptingPushes(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	link := <-hub.conn

	link.Close(wire.CloseResync, "resync")
	link.Close(connection.CloseGoingAway, "again")

	assert.True(t, link.Push(wire.Synced("late")))
	assert.Equal(t, wire.CloseResync, <-socket.code)
	require.Error(t, <-done)
	assert.Empty(t, socket.code)
}
