package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func seed(
	t *testing.T,
	store *decoration.Store,
) {
	t.Helper()
	keys := []decoration.Key{
		keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges"),
		keyOf(other, spaceOne, decoration.TargetFolder, "f1", "row.badges"),
		keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f2", "row.badges"),
		keyOf(gitOwner, spaceOne, decoration.TargetFile, "/a", "row.badges"),
		keyOf(gitOwner, spaceTwo, decoration.TargetFile, "/b", "row.badges"),
		keyOf(gitOwner, spaceTwo, decoration.TargetThread, "t1", "row.badges"),
	}
	for _, key := range keys {
		require.NoError(t, store.Set(context.Background(), key, itemsOf(decoration.KindBadge, `{}`)))
	}
}

func TestDeleteTarget(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	before := len(backing.signals)

	require.NoError(t, store.DeleteTarget(context.Background(), spaceOne, decoration.Target{Kind: decoration.TargetFolder, ID: "f1"}))

	require.Len(t, backing.entries, 4)
	require.Len(t, backing.signals, before+1)
	require.Equal(t, spaceOne, backing.signals[before].Target)
}

func TestDeleteTargetFileGone(t *testing.T) {
	store, backing := newStore()
	seed(t, store)

	require.NoError(t, store.DeleteTarget(context.Background(), spaceOne, decoration.Target{Kind: decoration.TargetFile, ID: "/a"}))

	require.NotContains(t, backing.entries, keyOf(gitOwner, spaceOne, decoration.TargetFile, "/a", "row.badges"))
	require.Len(t, backing.entries, 5)
}

func TestCloseSpaceDeletesOnlyItsFileEntries(t *testing.T) {
	store, backing := newStore()
	seed(t, store)

	require.NoError(t, store.CloseSpace(context.Background(), spaceOne))

	require.Len(t, backing.entries, 5)
	require.Contains(t, backing.entries, keyOf(gitOwner, spaceTwo, decoration.TargetFile, "/b", "row.badges"))
	require.NotContains(t, backing.entries, keyOf(gitOwner, spaceOne, decoration.TargetFile, "/a", "row.badges"))
}

func TestDeleteExtensionIsOneChangePerSpace(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	before := len(backing.signals)

	require.NoError(t, store.DeleteExtension(context.Background(), gitOwner))

	require.Len(t, backing.entries, 1)
	require.Contains(t, backing.entries, keyOf(other, spaceOne, decoration.TargetFolder, "f1", "row.badges"))
	require.Len(t, backing.signals, before+2)
	require.Equal(t, spaceOne, backing.signals[before].Target)
	require.Equal(t, spaceTwo, backing.signals[before+1].Target)
}

func TestDeleteNothingIsNotAChange(t *testing.T) {
	store, backing := newStore()

	require.NoError(t, store.DeleteExtension(context.Background(), gitOwner))

	require.Empty(t, backing.signals)
}

func TestDeleteRejectsIncompleteInput(t *testing.T) {
	folder := decoration.Target{Kind: decoration.TargetFolder, ID: "f1"}
	tests := []struct {
		name string
		call func(*decoration.Store) error
	}{
		{"target empty space", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), "", folder)
		}},
		{"target zero", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), spaceOne, decoration.Target{})
		}},
		{"target empty kind", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), spaceOne, decoration.Target{ID: "f1"})
		}},
		{"target empty id", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), spaceOne, decoration.Target{Kind: decoration.TargetFolder})
		}},
		{"close empty space", func(s *decoration.Store) error {
			return s.CloseSpace(context.Background(), "")
		}},
		{"extension empty owner", func(s *decoration.Store) error {
			return s.DeleteExtension(context.Background(), "")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			seed(t, store)
			before := len(backing.entries)

			var invalid fault.Invalid
			require.ErrorAs(t, tt.call(store), &invalid)
			require.Len(t, backing.entries, before)
		})
	}
}
