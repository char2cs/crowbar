package hub_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestHubSession_SubSendsTheSnapshotUnderTheScopeThenSyncs(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.reader.snap = read.Snapshot{Frames: []wire.Frame{entity("a"), entity("b")}, Unread: []string{"t1"}}
	client := rig.connect(t)

	client.sub(t, "space:s1")
	frames := []wire.Frame{client.socket.frame(t), client.socket.frame(t), client.socket.frame(t)}

	assert.Equal(t, []string{"entity:a", "entity:b", "synced:"}, wantedIDs(frames))
	for _, f := range frames {
		assert.Equal(t, "space:s1", f.Scope)
	}
	assert.Equal(t, []string{"t1"}, frames[2].Unread)
}

func TestHubSession_ASnapshotThatCannotBeReadEndsTheScopeOrTheConnection(t *testing.T) {
	t.Run("scope gone", func(t *testing.T) {
		rig := newHubRig(t, nil)
		rig.reader.err = problem.ErrNotFound
		client := rig.connect(t)

		client.sub(t, "space:s1")
		frame := client.socket.frame(t)

		assert.Equal(t, wire.ReasonRefused, frame.Reason)
		assert.Equal(t, problem.NotFound, frame.Problem.Code)
		client.leave(t)
		assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed}, rig.emitter.names())
	})
	t.Run("read failed", func(t *testing.T) {
		rig := newHubRig(t, nil)
		rig.reader.err = problem.ErrUnavailable
		client := rig.connect(t)

		client.sub(t, "space:s1")

		assert.Equal(t, wire.CloseResync, <-client.socket.code)
		<-client.done
	})
}
