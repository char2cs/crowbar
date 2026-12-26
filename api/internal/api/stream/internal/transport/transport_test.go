package transport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func TestDispatch_SubPassesTheWholeRequestToTheSession(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	req := wire.Request{Op: wire.OpSub, Scope: "chat:c1", Since: 4, Bytes: 9}

	socket.request(t, req)

	assert.Equal(t, req, <-hub.session.subs)
	assert.Equal(t, wire.Synced("chat:c1"), socket.frame(t))
	socket.readErr <- errPeerGone
	<-done
}

func TestDispatch_UnsubReleasesTheScopeAndPurgesItsQueuedFrames(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	conn := <-hub.conn
	conn.Push(wire.Synced("head"))
	<-socket.started
	conn.Push(wire.Synced("chat:c1"))

	socket.request(t, wire.Request{Op: wire.OpUnsub, Scope: "chat:c1"})
	socket.request(t, wire.Request{Op: "barrier"})

	assert.Equal(t, "chat:c1", <-hub.session.unsub)
	assert.Equal(t, wire.Synced("head"), socket.frame(t))
	assert.Equal(t, wire.FrameError, socket.frame(t).T)
	socket.readErr <- errPeerGone
	<-done
}
