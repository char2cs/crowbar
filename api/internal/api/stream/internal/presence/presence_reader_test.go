package presence_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestPresenceReader_SpacesSnapshotCarriesTheViewersOfEveryChat(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []event.Frame{event.Synced("")}})
	rig.spaces.snap = read.ReadSnapshot{Frames: []event.Frame{entity("s1")}}
	viewer := rig.connect(t)
	viewer.sub(t, "chat:t1")
	viewer.synced(t, "chat:t1")
	viewer.sub(t, "chat:t2")
	viewer.synced(t, "chat:t2")
	watcher := rig.connect(t)

	watcher.sub(t, "spaces")
	frames := []event.Frame{watcher.socket.frame(t), watcher.socket.frame(t), watcher.socket.frame(t), watcher.socket.frame(t)}

	assert.Equal(t, []string{"entity:s1", "entity:t1", "entity:t2", "synced:"}, wantedIDs(frames))
	assert.Equal(t, string(event.KindPresence), frames[1].Kind)
	assert.JSONEq(t, `{"viewers":1}`, string(frames[1].Data))
}

func TestPresenceReader_AFailedSpacesReadSendsNoRows(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.spaces.err = problem.ErrNotFound
	client := rig.connect(t)

	client.sub(t, "spaces")
	frame := client.socket.frame(t)

	assert.Equal(t, event.ReasonRefused, frame.Reason)
	assert.Equal(t, "spaces", frame.Scope)
}
