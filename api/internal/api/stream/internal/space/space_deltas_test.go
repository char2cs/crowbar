package space_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

var _ join.HubDeltas = (*space.SpaceDeltas)(nil)

func TestSpaceDeltas_FactsBecomeDeltas(t *testing.T) {
	scope := scope.Scope{Kind: scope.ScopeSpace, Key: "s1"}
	tests := []struct {
		name string
		fact event.Fact
		want []deltaSummary
	}{
		{name: "a changed folder is upserted", fact: event.Fact{Name: event.FolderChanged, Target: "f1", Seq: 6}, want: []deltaSummary{{id: "f1", gone: false, seq: 6}}},
		{name: "a created folder missing from the tree is gone", fact: event.Fact{Name: event.FolderCreated, Target: "zz", Seq: 7}, want: []deltaSummary{{id: "zz", gone: true, seq: 7}}},
		{name: "a deleted folder is gone", fact: event.Fact{Name: event.FolderDeleted, Target: "f2", Seq: 8}, want: []deltaSummary{{id: "f2", gone: true, seq: 8}}},
		{name: "a moved thread is placed", fact: event.Fact{Name: event.ThreadMoved, Target: "t1", Seq: 9}, want: []deltaSummary{{id: "t1", gone: false, seq: 9}}},
		{name: "a changed thread missing from the tree is gone", fact: event.Fact{Name: event.ThreadChanged, Target: "t9", Seq: 10}, want: []deltaSummary{{id: "t9", gone: true, seq: 10}}},
		{name: "a deleted thread is gone", fact: event.Fact{Name: event.ThreadDeleted, Target: "t1", Seq: 11}, want: []deltaSummary{{id: "t1", gone: true, seq: 11}}},
		{name: "a signal fact is forwarded", fact: event.Fact{Name: event.SlotChanged, Target: "s1"}, want: []deltaSummary{{id: "s1", gone: false, seq: 0}}},
		{name: "an unrelated fact yields nothing", fact: event.Fact{Name: event.SettingChanged}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := &fakeSpaceTree{snapshot: spaceTree()}
			got, err := space.NewSpaceDeltas(space.NewSourceSpace(tree, &fakeThreadInfos{}), tree).Deltas(t.Context(), scope, tt.fact)

			require.NoError(t, err)
			assert.Equal(t, tt.want, summaries(got))
		})
	}
}

type deltaSummary struct {
	id   string
	gone bool
	seq  int64
}

func summaries(
	deltas []read.ReadDelta,
) (
	out []deltaSummary,
) {
	for _, d := range deltas {
		out = append(out, deltaSummary{id: d.Frame.ID, gone: d.Frame.Gone, seq: d.Seq})
	}
	return out
}

func TestSpaceDeltas_AnUnreadableTreeFails(t *testing.T) {
	boom := errors.New("boom")
	tree := &fakeSpaceTree{err: boom}
	deltas := space.NewSpaceDeltas(space.NewSourceSpace(tree, &fakeThreadInfos{}), tree)
	scope := scope.Scope{Kind: scope.ScopeSpace, Key: "s1"}
	for _, name := range []event.Name{event.FolderChanged, event.ThreadCreated} {
		t.Run(string(name), func(t *testing.T) {
			_, err := deltas.Deltas(t.Context(), scope, event.Fact{Name: name, Target: "x"})

			require.ErrorIs(t, err, boom)
		})
	}
}
