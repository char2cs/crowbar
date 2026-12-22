package join_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type recordingPusher struct {
	mu     sync.Mutex
	limit  int
	frames []wire.Frame
	live   []wire.Frame
}

func (p *recordingPusher) Push(
	f wire.Frame,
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
	f wire.Frame,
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
	for _, f := range append(append([]wire.Frame{}, p.frames...), p.live...) {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func entity(
	id string,
) wire.Frame {
	return wire.Frame{T: wire.FrameEntity, Kind: "folder", ID: id}
}

func delta(
	seq int64,
) topic.Delta {
	return topic.Delta{Source: "outbox", Seq: seq, Frame: entity("e" + string(rune('0'+seq)))}
}

func spaceScope() subscription.Scope {
	return subscription.Scope{Kind: subscription.Space, Key: "s1"}
}

func offerHeld(
	joined *join.Join,
	n int,
) {
	for i := range n {
		joined.Offer(delta(int64(i + 1)))
	}
}

func TestJoin_SnapshotThenOnlyWhatTheCursorDoesNotCover(t *testing.T) {
	out := &recordingPusher{}
	joined := join.NewJoin(spaceScope(), out)
	require.True(t, joined.Offer(delta(1)))
	require.True(t, joined.Offer(delta(2)))
	require.True(t, joined.Offer(delta(3)))
	require.True(t, joined.Offer(topic.Delta{Frame: wire.Frame{T: wire.FrameSignal, Kind: "fs"}}))
	assert.Empty(t, out.ids(), "nothing reaches the client before the snapshot")

	completed := joined.Complete(topic.Snapshot{
		Frames: []wire.Frame{entity("a")},
		Unread: []string{"t1"},
		Cursor: topic.Cursor{"outbox": 2},
	})
	require.True(t, joined.Offer(delta(2)))
	require.True(t, joined.Offer(delta(4)))

	assert.True(t, completed)
	assert.Equal(t, []string{"entity:a", "synced:"}, wantedIDs(out.frames))
	assert.Equal(t, []string{"entity:e3", "signal:", "entity:e4"}, wantedIDs(out.live))
	assert.Equal(t, []string{"t1"}, out.frames[1].Unread)
	for _, f := range append(append([]wire.Frame{}, out.frames...), out.live...) {
		assert.Equal(t, "space:s1", f.Scope)
	}
}

func wantedIDs(
	frames []wire.Frame,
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
		snap  topic.Snapshot
		held  int
	}{
		{"snapshot frame refused", 1, topic.Snapshot{Frames: []wire.Frame{entity("a"), entity("b")}}, 0},
		{"synced refused", 1, topic.Snapshot{Frames: []wire.Frame{entity("a")}}, 0},
		{"held delta refused", 2, topic.Snapshot{Frames: []wire.Frame{entity("a")}}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &recordingPusher{limit: tt.limit}
			joined := join.NewJoin(spaceScope(), out)
			offerHeld(joined, tt.held)

			assert.False(t, joined.Complete(tt.snap))
			assert.False(t, joined.Offer(delta(9)))
			assert.False(t, joined.Complete(tt.snap))
		})
	}
}

func TestJoin_OfferRefusesPastTheQueueWhileTheReadIsOutstanding(t *testing.T) {
	joined := join.NewJoin(spaceScope(), &recordingPusher{})
	for i := range wire.QueueSize {
		require.True(t, joined.Offer(topic.Delta{Frame: entity("x"), Seq: int64(i + 1)}))
	}

	assert.False(t, joined.Offer(delta(1)))
	assert.False(t, joined.Complete(topic.Snapshot{}))
}

func TestJoin_OfferAfterOpenReportsAFullLiveQueue(t *testing.T) {
	out := &recordingPusher{limit: 2}
	joined := join.NewJoin(spaceScope(), out)
	require.True(t, joined.Complete(topic.Snapshot{Frames: []wire.Frame{}}))
	require.True(t, joined.Offer(delta(1)))

	assert.False(t, joined.Offer(delta(2)))
}

func TestJoinSendsNothingOnceDiscarded(t *testing.T) {
	out := &recordingPusher{}
	joined := join.NewJoin(spaceScope(), out)
	require.True(t, joined.Offer(delta(1)))

	joined.Discard()

	require.True(t, joined.Complete(topic.Snapshot{Frames: []wire.Frame{entity("a")}}))
	require.True(t, joined.Offer(delta(2)))
	require.Empty(t, out.ids())
}
