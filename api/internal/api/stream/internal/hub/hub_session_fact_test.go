package hub_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestHubSession_AFactReachesOnlyTheClientsHoldingItsScope(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.out = []read.Delta{{Frame: entity("changed")}}
	holder, other := rig.connect(t), rig.connect(t)
	holder.sub(t, "space:s1")
	holder.synced(t, "space:s1")
	other.sub(t, "space:s2")
	other.synced(t, "space:s2")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1", Target: "f1"}))
	frame := holder.socket.frame(t)
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s2", Target: "f1"}))
	otherFrame := other.socket.frame(t)

	assert.Equal(t, "entity:changed", frame.T+":"+frame.ID)
	assert.Equal(t, "space:s1", frame.Scope)
	assert.Equal(t, "space:s2", otherFrame.Scope)
	assert.Equal(t, []scope.Scope{
		{Kind: scope.Space, Key: "s1"},
		{Kind: scope.Space, Key: "s2"},
	}, rig.deltas.scopes)
}

func TestHubSession_ADeltaTheSnapshotCoversIsDropped(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.reader.snap = read.Snapshot{Cursor: read.Cursor{"folder": 5}}
	rig.deltas.out = []read.Delta{
		{Source: "folder", Seq: 5, Frame: entity("covered")},
		{Source: "folder", Seq: 6, Frame: entity("fresh")},
	}
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))
	frame := client.socket.frame(t)

	assert.Equal(t, "fresh", frame.ID)
}

func TestHubSession_AResyncFactClosesTheSpaceScopeForTheClient(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.out = []read.Delta{{Frame: entity("after")}}
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.Resync, Space: "s1", Target: "s1"}))
	frame := client.socket.frame(t)
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	assert.Equal(t, wire.FrameClosed, frame.T)
	assert.Equal(t, wire.ReasonResync, frame.Reason)
	assert.Equal(t, "space:s1", frame.Scope)
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}

func TestHubSession_AFactTheSourceCannotTurnIntoDeltasEndsTheConnection(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.err = problem.ErrUnavailable
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))

	assert.Equal(t, wire.CloseResync, <-client.socket.code)
	<-client.done
}

func TestHubSession_AFactOfAScopeWithoutDeltasOrAJoinIsIgnored(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.ThreadChanged, Space: "s9", Target: "t1"}))
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	assert.Empty(t, rig.deltas.scopes)
}
