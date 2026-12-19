package stream_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestHubSession_SubRefusesWhatAdmissionRefuses(t *testing.T) {
	tests := []struct {
		name  string
		scope string
	}{
		{"unknown kind", "nope:x"},
		{"keyed scope without a key", "space"},
		{"scope too long", "space:" + strings.Repeat("x", wire.MaxScopeLen)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHubRig(t, nil)
			client := rig.connect(t)

			client.sub(t, tt.scope)
			frame := client.socket.frame(t)

			assert.Equal(t, wire.FrameClosed, frame.T)
			assert.Equal(t, wire.ReasonRefused, frame.Reason)
			assert.Equal(t, problem.InvalidArgument, frame.Problem.Code)
			assert.Empty(t, rig.emitter.names())
		})
	}
}

func TestHubSession_UnsubLeavesTheScopeAndStopsItsFacts(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.out = []stream.ReadDelta{{Frame: entity("late")}}
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	client.unsub(t, "space:s1")
	client.sub(t, "space:s2")
	client.synced(t, "space:s2")
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s2"}))

	frame := client.socket.frame(t)
	assert.Equal(t, "space:s2", frame.Scope)
	assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed, event.SpaceOpened}, rig.emitter.names())
}

func TestHubSession_UnsubOfAnUnknownScopeIsIgnored(t *testing.T) {
	rig := newHubRig(t, nil)
	client := rig.connect(t)

	client.unsub(t, "nope")
	client.unsub(t, "space:never")
	client.sub(t, "space:s1")

	client.synced(t, "space:s1")
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}

func TestHubSession_ASubscribedScopeIsSnapshottedAgain(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.reader.snap = stream.ReadSnapshot{Frames: []wire.Frame{entity("a")}}
	client := rig.connect(t)

	client.sub(t, "space:s1")
	client.synced(t, "space:s1")
	client.sub(t, "space:s1")
	frames := []wire.Frame{client.socket.frame(t), client.socket.frame(t)}

	assert.Equal(t, []string{"entity:a", "synced:"}, wantedIDs(frames))
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}
