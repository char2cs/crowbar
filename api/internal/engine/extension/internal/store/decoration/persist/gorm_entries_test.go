package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestGormSetGetSnapshot(t *testing.T) {
	ctx := context.Background()
	g := newGormRig(t)
	first := badge(gitOwner, "f1")
	second := keyOf(gitOwner, spaceOne, subject.TargetThread, "t1", "row.subtitle")

	g.set(t, first, `{"text":"M"}`)
	require.NoError(t, g.store.Items.Set(ctx, second, itemsOf(subject.KindSubtitle, `{"text":"main"}`)))
	items, err := g.store.Items.Get(ctx, first)
	require.NoError(t, err)
	snapshot, err := g.store.Revisions.Snapshot(ctx, spaceOne)
	require.NoError(t, err)

	require.Equal(t, itemsOf(subject.KindBadge, `{"text":"M"}`), items)
	require.Equal(t, uint64(2), snapshot.Revision)
	require.Len(t, snapshot.Entries, 2)
	require.Equal(t, first, snapshot.Entries[0].Key)
	require.Equal(t, uint64(1), snapshot.Entries[0].Revision)
	require.Equal(t, second, snapshot.Entries[1].Key)
}

func TestGormGetUnknownKeyIsEmpty(t *testing.T) {
	g := newGormRig(t)

	items, err := g.store.Items.Get(context.Background(), badge(gitOwner, "missing"))

	require.NoError(t, err)
	require.Empty(t, items)
}

func TestGormClear(t *testing.T) {
	ctx := context.Background()
	g := newGormRig(t)
	key := badge(gitOwner, "f1")
	g.set(t, key, `{}`)

	require.NoError(t, g.store.Items.Clear(ctx, key))
	items, err := g.store.Items.Get(ctx, key)
	require.NoError(t, err)
	snapshot, err := g.store.Revisions.Snapshot(ctx, spaceOne)
	require.NoError(t, err)

	require.Empty(t, items)
	require.Empty(t, snapshot.Entries)
	require.Equal(t, uint64(2), snapshot.Revision)
}
