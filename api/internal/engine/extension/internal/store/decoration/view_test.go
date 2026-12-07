package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestSnapshotCarriesRevision(t *testing.T) {
	store, _ := newStore()
	seed(t, store)

	snapshot, err := store.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(4), snapshot.Revision)
	require.Len(t, snapshot.Entries, 4)
	for _, entry := range snapshot.Entries {
		require.Equal(t, spaceOne, entry.Key.Space)
	}
	require.IsIncreasing(t, keysOf(snapshot.Entries))
}

func TestSnapshotOfEmptySpace(t *testing.T) {
	store, _ := newStore()

	snapshot, err := store.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Zero(t, snapshot.Revision)
	require.Empty(t, snapshot.Entries)
}

func TestSnapshotRevisionAdvancesOnRemoval(t *testing.T) {
	store, _ := newStore()
	seed(t, store)
	require.NoError(t, store.DeleteExtension(context.Background(), other))

	snapshot, err := store.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(5), snapshot.Revision)
	require.Len(t, snapshot.Entries, 3)
}

func keysOf(
	entries []decoration.Entry,
) (
	keys []string,
) {
	keys = make([]string, 0, len(entries))
	for _, entry := range entries {
		keys = append(keys, entry.Key.String())
	}
	return keys
}
