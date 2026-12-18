package join_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type recordingPusher struct {
	mu     sync.Mutex
	limit  int
	frames []event.Frame
	live   []event.Frame
}

func (p *recordingPusher) Push(
	f event.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.frames = append(p.frames, f)
	return true
}

func (p *recordingPusher) PushLive(
	f event.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.live = append(p.live, f)
	return true
}

func (p *recordingPusher) ids() (ids []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, f := range append(append([]event.Frame{}, p.frames...), p.live...) {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func entity(
	id string,
) event.Frame {
	return event.Frame{T: event.FrameEntity, Kind: "folder", ID: id}
}

func delta(
	seq int64,
) read.ReadDelta {
	return read.ReadDelta{Source: "outbox", Seq: seq, Frame: entity("e" + string(rune('0'+seq)))}
}

func spaceScope() scope.Scope {
	return scope.Scope{Kind: scope.ScopeSpace, Key: "s1"}
}

func offerHeld(
	join *join.ReadJoin,
	n int,
) {
	for i := range n {
		join.Offer(delta(int64(i + 1)))
	}
}

func TestJoin_SnapshotThenOnlyWhatTheCursorDoesNotCover(t *testing.T) {
	out := &recordingPusher{}
	join := join.NewReadJoin(spaceScope(), out)
	require.True(t, join.Offer(delta(1)))
	require.True(t, join.Offer(delta(2)))
	require.True(t, join.Offer(delta(3)))
	require.True(t, join.Offer(read.ReadDelta{Frame: event.Frame{T: event.FrameSignal, Kind: "fs"}}))
	assert.Empty(t, out.ids(), "nothing reaches the client before the snapshot")

	completed := join.Complete(read.ReadSnapshot{
		Frames: []event.Frame{entity("a")},
		Unread: []string{"t1"},
		Cursor: read.ReadCursor{"outbox": 2},
	})
	require.True(t, join.Offer(delta(2)))
	require.True(t, join.Offer(delta(4)))

	assert.True(t, completed)
	assert.Equal(t, []string{"entity:a", "synced:"}, wantedIDs(out.frames))
	assert.Equal(t, []string{"entity:e3", "signal:", "entity:e4"}, wantedIDs(out.live))
	assert.Equal(t, []string{"t1"}, out.frames[1].Unread)
	for _, f := range append(append([]event.Frame{}, out.frames...), out.live...) {
		assert.Equal(t, "space:s1", f.Scope)
	}
}

func wantedIDs(
	frames []event.Frame,
) (
	ids []string,
) {
	for _, f := range frames {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func TestJoin_FailsWhenTheClientCannotTakeTheJoin(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		snap  read.ReadSnapshot
		held  int
	}{
		{"snapshot frame refused", 1, read.ReadSnapshot{Frames: []event.Frame{entity("a"), entity("b")}}, 0},
		{"synced refused", 1, read.ReadSnapshot{Frames: []event.Frame{entity("a")}}, 0},
		{"held delta refused", 2, read.ReadSnapshot{Frames: []event.Frame{entity("a")}}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &recordingPusher{limit: tt.limit}
			join := join.NewReadJoin(spaceScope(), out)
			offerHeld(join, tt.held)

			assert.False(t, join.Complete(tt.snap))
			assert.False(t, join.Offer(delta(9)))
			assert.False(t, join.Complete(tt.snap))
		})
	}
}

func TestJoin_OfferRefusesPastTheQueueWhileTheReadIsOutstanding(t *testing.T) {
	join := join.NewReadJoin(spaceScope(), &recordingPusher{})
	for i := range event.QueueSize {
		require.True(t, join.Offer(read.ReadDelta{Frame: entity("x"), Seq: int64(i + 1)}))
	}

	assert.False(t, join.Offer(delta(1)))
	assert.False(t, join.Complete(read.ReadSnapshot{}))
}

func TestJoin_OfferAfterOpenReportsAFullLiveQueue(t *testing.T) {
	out := &recordingPusher{limit: 2}
	join := join.NewReadJoin(spaceScope(), out)
	require.True(t, join.Complete(read.ReadSnapshot{Frames: []event.Frame{}}))
	require.True(t, join.Offer(delta(1)))

	assert.False(t, join.Offer(delta(2)))
}
