package stream_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func TestSessions_PublishReachesOnlyTheClientsHoldingSpaces(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}})
	watcher, bystander, viewer := rig.connect(t), rig.connect(t), rig.connect(t)
	watcher.sub(t, "spaces")
	watcher.synced(t, "spaces")
	bystander.sub(t, "space:s1")
	bystander.synced(t, "space:s1")

	viewer.sub(t, "chat:t1")
	viewer.synced(t, "chat:t1")
	viewer.unsub(t, "chat:t1")
	viewer.leave(t)

	opened, closed := watcher.socket.frame(t), watcher.socket.frame(t)
	assert.Equal(t, "spaces", opened.Scope)
	assert.Equal(t, string(wire.KindPresence), opened.Kind)
	assert.JSONEq(t, `{"viewers":1}`, string(opened.Data))
	assert.True(t, closed.Gone)
	assert.Equal(t, "t1", closed.ID)
}
