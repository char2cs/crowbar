package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestGormSetRevisions(t *testing.T) {
	tests := []struct {
		name     string
		again    string
		revision uint64
		signals  int
	}{
		{name: "same payload changes nothing", again: `{"text":"M"}`, revision: 1, signals: 1},
		{name: "new payload replaces the entry", again: `{"text":"A"}`, revision: 2, signals: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGormRig(t)
			key := Badge(GitOwner, "f1")
			g.Set(t, key, `{"text":"M"}`)

			g.Set(t, key, tt.again)
			snapshot, err := g.Store.Snapshot(context.Background(), SpaceOne)

			require.NoError(t, err)
			require.Equal(t, tt.revision, snapshot.Revision)
			require.Len(t, snapshot.Entries, 1)
			require.Equal(t, tt.revision, snapshot.Entries[0].Revision)
			require.Len(t, g.Log.Signals, tt.signals)
		})
	}
}

func TestGormSpacesKeepSeparateRevisions(t *testing.T) {
	ctx := context.Background()
	g := NewGormRig(t)
	g.Set(t, Badge(GitOwner, "f1"), `{}`)
	g.Set(t, Badge(GitOwner, "f2"), `{}`)
	elsewhere := KeyOf(GitOwner, SpaceTwo, subject.TargetFolder, "f1", "row.badges")
	g.Set(t, elsewhere, `{}`)

	one, err := g.Store.Snapshot(ctx, SpaceOne)
	require.NoError(t, err)
	two, err := g.Store.Snapshot(ctx, SpaceTwo)
	require.NoError(t, err)

	require.Equal(t, uint64(2), one.Revision)
	require.Equal(t, uint64(1), two.Revision)
}
