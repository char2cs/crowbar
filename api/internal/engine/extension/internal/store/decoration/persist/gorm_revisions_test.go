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
			g := newGormRig(t)
			key := badge(gitOwner, "f1")
			g.set(t, key, `{"text":"M"}`)

			g.set(t, key, tt.again)
			snapshot, err := g.store.Revisions.Snapshot(context.Background(), spaceOne)

			require.NoError(t, err)
			require.Equal(t, tt.revision, snapshot.Revision)
			require.Len(t, snapshot.Entries, 1)
			require.Equal(t, tt.revision, snapshot.Entries[0].Revision)
			require.Len(t, g.log.signals, tt.signals)
		})
	}
}

func TestGormSpacesKeepSeparateRevisions(t *testing.T) {
	ctx := context.Background()
	g := newGormRig(t)
	g.set(t, badge(gitOwner, "f1"), `{}`)
	g.set(t, badge(gitOwner, "f2"), `{}`)
	elsewhere := keyOf(gitOwner, spaceTwo, subject.TargetFolder, "f1", "row.badges")
	g.set(t, elsewhere, `{}`)

	one, err := g.store.Revisions.Snapshot(ctx, spaceOne)
	require.NoError(t, err)
	two, err := g.store.Revisions.Snapshot(ctx, spaceTwo)
	require.NoError(t, err)

	require.Equal(t, uint64(2), one.Revision)
	require.Equal(t, uint64(1), two.Revision)
}
