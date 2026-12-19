package stream_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func blockedConnection(
	t *testing.T,
) (
	*stream.Connection,
	*fakeSocket,
) {
	t.Helper()
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	conn := <-hub.conn
	t.Cleanup(func() {
		conn.Close(stream.CloseGoingAway, "")
		<-done
	})
	conn.Push(wire.Synced("head"))
	<-socket.started
	return conn, socket
}

func TestConnection_PurgeDropsOnlyTheNamedScope(t *testing.T) {
	conn, socket := blockedConnection(t)
	for _, scope := range []string{"a", "b", "a", "c"} {
		conn.Push(wire.Synced(scope))
	}

	conn.Purge("a")

	var got []string
	for range 3 {
		got = append(got, socket.frame(t).Scope)
	}
	assert.Equal(t, []string{"head", "b", "c"}, got)
}

func TestConnection_LiveFramesAreRefusedPastTheQueueSize(t *testing.T) {
	conn, _ := blockedConnection(t)
	for i := range wire.QueueSize {
		require.True(t, conn.PushLive(wire.Synced("live")), "frame %d", i)
	}

	assert.False(t, conn.PushLive(wire.Synced("live")))
	assert.True(t, conn.Push(wire.Synced("control")))
}

func TestConnection_NoFrameIsAcceptedPastTheHardQueueSize(t *testing.T) {
	conn, _ := blockedConnection(t)
	for i := range wire.HardQueueSize {
		require.True(t, conn.Push(wire.Synced("x")), "frame %d", i)
	}

	assert.False(t, conn.Push(wire.Synced("x")))
}

func TestConnection_PurgeFreesTheLiveBudget(t *testing.T) {
	conn, _ := blockedConnection(t)
	for range wire.QueueSize {
		conn.PushLive(wire.Synced("live"))
	}

	conn.Purge("live")

	assert.True(t, conn.PushLive(wire.Synced("live")))
}

func TestConnection_AwaitWaitsForRoomInTheQueue(t *testing.T) {
	conn, socket := blockedConnection(t)
	for range wire.QueueSize {
		conn.Push(wire.Synced("x"))
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	assert.False(t, conn.Await(cancelled))

	ready := make(chan bool, 1)
	go func() { ready <- conn.Await(t.Context()) }()
	socket.frame(t)

	assert.True(t, <-ready)
}

func TestConnection_AwaitGivesUpOnceTheConnectionEnds(t *testing.T) {
	conn, _ := blockedConnection(t)
	for range wire.QueueSize {
		conn.Push(wire.Synced("x"))
	}
	ready := make(chan bool, 1)
	go func() { ready <- conn.Await(t.Context()) }()

	conn.Close(stream.CloseGoingAway, "")

	assert.False(t, <-ready)
}

func TestConnection_ASyncedFrameEndsTheSnapshotClaim(t *testing.T) {
	tests := []struct {
		name  string
		setup func(c *stream.Connection)
		want  bool
	}{
		{"unclaimed scope", func(*stream.Connection) {}, true},
		{"begun snapshot", func(c *stream.Connection) { c.BeginSnapshot("projects") }, false},
		{"claimed snapshot", func(c *stream.Connection) { c.ClaimSnapshot("projects") }, false},
		{"ended snapshot", func(c *stream.Connection) {
			c.BeginSnapshot("projects")
			c.EndSnapshot("projects")
		}, true},
		{"purged snapshot", func(c *stream.Connection) {
			c.BeginSnapshot("projects")
			c.Purge("projects")
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn, _ := blockedConnection(t)
			tt.setup(conn)

			assert.Equal(t, tt.want, conn.ClaimSnapshot("projects"))
		})
	}
}

func TestConnection_DeliveringSyncedReleasesTheSnapshot(t *testing.T) {
	conn, socket := blockedConnection(t)
	conn.BeginSnapshot("projects")
	conn.Push(wire.Synced("projects"))
	socket.frame(t)
	socket.frame(t)

	assert.True(t, conn.ClaimSnapshot("projects"))
}

func TestConnection_ClosingStopsDeliveryAndKeepsAcceptingPushes(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	conn := <-hub.conn

	conn.Close(wire.CloseResync, "resync")
	conn.Close(stream.CloseGoingAway, "again")

	assert.True(t, conn.Push(wire.Synced("late")))
	assert.Equal(t, wire.CloseResync, <-socket.code)
	require.Error(t, <-done)
	assert.Empty(t, socket.code)
}
