package conn_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"encoding/json"
	"errors"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func blockedConnection(
	t *testing.T,
) (
	*conn.Connection,
	*fakeSocket,
) {
	t.Helper()
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	link := <-hub.conn
	t.Cleanup(func() {
		link.Close(conn.CloseGoingAway, "")
		<-done
	})
	link.Push(event.Synced("head"))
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

func (f *fakeSocket) request(
	t testing.TB,
	req event.Request,
) {
	t.Helper()
	raw, err := json.Marshal(req)
	require.NoError(t, err)
	select {
	case f.in <- raw:
	case <-f.closed:
		require.FailNow(t, "closed before the request")
	}
}

func (f *fakeSocket) frame(
	t testing.TB,
) (
	frame event.Frame,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal(<-f.out, &frame))
	return frame
}

func newFakeHub() *fakeHub {
	return &fakeHub{
		opening: []event.Frame{event.Ready("e1")},
		conn:    make(chan *conn.Connection, 1),
		session: &fakeSession{
			subs:  make(chan event.Request, 8),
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
	go func() { result <- dispatch.Serve(ctx, socket, hub) }()
	return result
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

var errPeerGone = errors.New("peer gone")

type fakeSession struct {
	conn  *conn.Connection
	subs  chan event.Request
	unsub chan string
	shut  chan struct{}
}

type fakeHub struct {
	err     error
	opening []event.Frame
	conn    chan *conn.Connection
	session *fakeSession
}

func (s *fakeSession) Sub(
	_ context.Context,
	req event.Request,
) {
	s.subs <- req
	s.conn.Push(event.Synced(req.Scope))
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
	c *conn.Connection,
) (
	dispatch.DispatchSession,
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
		link.Push(event.Synced(scope))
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
	for i := range event.QueueSize {
		require.True(t, link.PushLive(event.Synced("live")), "frame %d", i)
	}

	assert.False(t, link.PushLive(event.Synced("live")))
	assert.True(t, link.Push(event.Synced("control")))
}

func TestConnection_NoFrameIsAcceptedPastTheHardQueueSize(t *testing.T) {
	link, _ := blockedConnection(t)
	for i := range event.HardQueueSize {
		require.True(t, link.Push(event.Synced("x")), "frame %d", i)
	}

	assert.False(t, link.Push(event.Synced("x")))
}

func TestConnection_PurgeFreesTheLiveBudget(t *testing.T) {
	link, _ := blockedConnection(t)
	for range event.QueueSize {
		link.PushLive(event.Synced("live"))
	}

	link.Purge("live")

	assert.True(t, link.PushLive(event.Synced("live")))
}

func TestConnection_AwaitWaitsForRoomInTheQueue(t *testing.T) {
	link, socket := blockedConnection(t)
	for range event.QueueSize {
		link.Push(event.Synced("x"))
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
	for range event.QueueSize {
		link.Push(event.Synced("x"))
	}
	ready := make(chan bool, 1)
	go func() { ready <- link.Await(t.Context()) }()

	link.Close(conn.CloseGoingAway, "")

	assert.False(t, <-ready)
}

func TestConnection_ASyncedFrameEndsTheSnapshotClaim(t *testing.T) {
	tests := []struct {
		name  string
		setup func(c *conn.Connection)
		want  bool
	}{
		{"unclaimed scope", func(*conn.Connection) {}, true},
		{"begun snapshot", func(c *conn.Connection) { c.BeginSnapshot("projects") }, false},
		{"claimed snapshot", func(c *conn.Connection) { c.ClaimSnapshot("projects") }, false},
		{"ended snapshot", func(c *conn.Connection) {
			c.BeginSnapshot("projects")
			c.EndSnapshot("projects")
		}, true},
		{"purged snapshot", func(c *conn.Connection) {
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
	link.Push(event.Synced("projects"))
	socket.frame(t)
	socket.frame(t)

	assert.True(t, link.ClaimSnapshot("projects"))
}

func TestConnection_ClosingStopsDeliveryAndKeepsAcceptingPushes(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	link := <-hub.conn

	link.Close(event.CloseResync, "resync")
	link.Close(conn.CloseGoingAway, "again")

	assert.True(t, link.Push(event.Synced("late")))
	assert.Equal(t, event.CloseResync, <-socket.code)
	require.Error(t, <-done)
	assert.Empty(t, socket.code)
}
