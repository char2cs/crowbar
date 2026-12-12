package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestRevisionIncrementsOncePerChange(t *testing.T) {
	store, backing := newStore()
	keyA := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges")
	keyB := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f2", "row.badges")

	require.NoError(t, store.Set(context.Background(), keyA, itemsOf(decoration.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), keyB, itemsOf(decoration.KindBadge, `{}`)))
	require.NoError(t, store.Clear(context.Background(), keyA))

	require.Equal(t, uint64(3), backing.revisions[spaceOne])
	require.Equal(t, uint64(2), backing.entries[keyB].Revision)
	require.Equal(t, uint64(3), changeOf(t, backing.facts[2]).Revision)
}

func TestStoreAdvance_SharesTheCounterWithChanges(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, itemsOf(decoration.KindBadge, `{}`)))

	advanced, err := store.Advance(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(2), advanced)
	require.Equal(t, uint64(2), backing.revisions[spaceOne])
}
