package roster_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/roster"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestSpacesDeltas_FactsBecomeFrames(t *testing.T) {
	listed := fakeSpaces{listed: []space.Space{{ID: "a", Name: "Alpha", Theme: `{}`}}}
	alpha := json.RawMessage(`{"id":"a","name":"Alpha","root":"","order":0,"theme":"{}"}`)
	changed := json.RawMessage(`{"id":"git","state":"enabled","version":"1.0.0"}`)
	tests := []struct {
		name string
		fact event.Fact
		want []topic.Delta
	}{
		{
			name: "a changed space is upserted",
			fact: event.Fact{Name: event.SpaceChanged, Target: "a", Source: "space", Seq: 4},
			want: []topic.Delta{{Source: "space", Seq: 4, Frame: wire.Frame{T: wire.FrameEntity, Kind: "space", ID: "a", Data: alpha}}},
		},
		{
			name: "a changed space that is no longer listed is gone",
			fact: event.Fact{Name: event.SpaceChanged, Target: "z", Source: "space", Seq: 5},
			want: []topic.Delta{{Source: "space", Seq: 5, Frame: wire.Frame{T: wire.FrameEntity, Kind: "space", ID: "z", Gone: true}}},
		},
		{
			name: "a deleted space is gone",
			fact: event.Fact{Name: event.SpaceDeleted, Target: "a", Source: "space", Seq: 6},
			want: []topic.Delta{{Source: "space", Seq: 6, Frame: wire.Frame{T: wire.FrameEntity, Kind: "space", ID: "a", Gone: true}}},
		},
		{
			name: "an extension change is a signal no cursor covers",
			fact: event.Fact{Name: event.ExtensionChanged, Target: "git", Source: "extension", Seq: 1, Payload: changed},
			want: []topic.Delta{{Frame: wire.Frame{T: wire.FrameSignal, Kind: "extension.changed", ID: "git", Data: changed}}},
		},
		{name: "another fact yields nothing", fact: event.Fact{Name: event.FolderChanged, Target: "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deltas := roster.NewDeltas(roster.NewSource(listed, fakeHead{}))

			got, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Spaces}, tt.fact)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSpacesDeltas_OnlyEntitiesAreCoveredByTheSnapshot(t *testing.T) {
	src := roster.NewSource(fakeSpaces{listed: []space.Space{{ID: "a"}}}, fakeHead{cursor: topic.Cursor{"space": 9, "extension": 9}})
	scope := subscription.Scope{Kind: subscription.Spaces}
	out := &recordingPusher{}
	joined := join.NewJoin(scope, out)
	snap, err := src.Read(t.Context(), "")
	require.NoError(t, err)
	require.True(t, joined.Complete(snap))

	for _, fact := range []event.Fact{
		{Name: event.SpaceChanged, Target: "a", Source: "space", Seq: 9},
		{Name: event.ExtensionChanged, Target: "git", Source: "extension", Seq: 9},
		{Name: event.SpaceDeleted, Target: "a", Source: "space", Seq: 10},
	} {
		got, err := roster.NewDeltas(src).Deltas(t.Context(), scope, fact)
		require.NoError(t, err)
		for _, d := range got {
			require.True(t, joined.Offer(d))
		}
	}

	assert.Equal(t, []string{"signal:git", "entity:a"}, wantedIDs(out.live))
}

func TestSpacesDeltas_AnUnlistableRosterFails(t *testing.T) {
	boom := errors.New("boom")
	deltas := roster.NewDeltas(roster.NewSource(fakeSpaces{err: boom}, fakeHead{}))

	_, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Spaces}, event.Fact{Name: event.SpaceChanged, Target: "a"})

	require.ErrorIs(t, err, boom)
}
