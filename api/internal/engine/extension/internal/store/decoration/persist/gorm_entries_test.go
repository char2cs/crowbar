package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist/persisttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestGormSetGetSnapshot(t *testing.T) {
	ctx := context.Background()
	g := persisttest.NewGormRig(t)
	first := persisttest.Badge(decorationtest.GitOwner, "f1")
	second := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetThread, "t1", "row.subtitle")

	g.Set(t, first, `{"text":"M"}`)
	require.NoError(t, g.Store.Set(ctx, second, decorationtest.ItemsOf(facet.KindSubtitle, `{"text":"main"}`)))
	items, err := g.Store.Get(ctx, first)
	require.NoError(t, err)
	snapshot, err := g.Store.Snapshot(ctx, decorationtest.SpaceOne)
	require.NoError(t, err)

	require.Equal(t, decorationtest.ItemsOf(facet.KindBadge, `{"text":"M"}`), items)
	require.Equal(t, uint64(2), snapshot.Revision)
	require.Len(t, snapshot.Entries, 2)
	require.Equal(t, first, snapshot.Entries[0].Key)
	require.Equal(t, uint64(1), snapshot.Entries[0].Revision)
	require.Equal(t, second, snapshot.Entries[1].Key)
}

func TestGormGetUnknownKeyIsEmpty(t *testing.T) {
	g := persisttest.NewGormRig(t)

	items, err := g.Store.Get(context.Background(), persisttest.Badge(decorationtest.GitOwner, "missing"))

	require.NoError(t, err)
	require.Empty(t, items)
}

func TestGormClear(t *testing.T) {
	ctx := context.Background()
	g := persisttest.NewGormRig(t)
	key := persisttest.Badge(decorationtest.GitOwner, "f1")
	g.Set(t, key, `{}`)

	require.NoError(t, g.Store.Clear(ctx, key))
	items, err := g.Store.Get(ctx, key)
	require.NoError(t, err)
	snapshot, err := g.Store.Snapshot(ctx, decorationtest.SpaceOne)
	require.NoError(t, err)

	require.Empty(t, items)
	require.Empty(t, snapshot.Entries)
	require.Equal(t, uint64(2), snapshot.Revision)
}
