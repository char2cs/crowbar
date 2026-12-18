package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestDispatch_SubPassesTheWholeRequestToTheSession(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	req := event.Request{Op: event.OpSub, Scope: "chat:c1", Since: 4, Bytes: 9}

	socket.request(t, req)

	assert.Equal(t, req, <-hub.session.subs)
	assert.Equal(t, event.Synced("chat:c1"), socket.frame(t))
	socket.readErr <- errPeerGone
	<-done
}

func TestDispatch_UnsubReleasesTheScopeAndPurgesItsQueuedFrames(t *testing.T) {
	socket, hub := newFakeSocket(), newFakeHub()
	hub.opening = nil
	done := served(t.Context(), socket, hub)
	conn := <-hub.conn
	conn.Push(event.Synced("head"))
	<-socket.started
	conn.Push(event.Synced("chat:c1"))

	socket.request(t, event.Request{Op: event.OpUnsub, Scope: "chat:c1"})
	socket.request(t, event.Request{Op: "barrier"})

	assert.Equal(t, "chat:c1", <-hub.session.unsub)
	assert.Equal(t, event.Synced("head"), socket.frame(t))
	assert.Equal(t, event.FrameError, socket.frame(t).T)
	socket.readErr <- errPeerGone
	<-done
}
