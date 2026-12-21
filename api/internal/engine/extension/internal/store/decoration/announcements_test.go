package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestChangesAreSignalledOnlyAfterTheyCommit(t *testing.T) {
	tests := []struct {
		name string
		run  func(store decoration.Store) error
	}{
		{"set", func(store decoration.Store) error {
			return store.Items.Set(context.Background(), keyOf(other, spaceOne, subject.TargetFolder, "f9", "row.badges"), itemsOf(subject.KindBadge, `{}`))
		}},
		{"clear", func(store decoration.Store) error {
			return store.Items.Clear(context.Background(), keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"))
		}},
		{"delete target", func(store decoration.Store) error {
			return store.Removing.DeleteTarget(context.Background(), spaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f1"})
		}},
		{"close space", func(store decoration.Store) error {
			return store.Revisions.CloseSpace(context.Background(), spaceOne)
		}},
		{"delete extension", func(store decoration.Store) error {
			return store.Removing.DeleteExtension(context.Background(), gitOwner)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			seed(t, store)
			entries := len(backing.entries)
			revisions := backing.revisions[spaceOne]
			signals := len(backing.signals)
			backing.commitErr = errCommit

			err := tt.run(store)

			require.ErrorIs(t, err, errCommit)
			require.Len(t, backing.entries, entries)
			require.Equal(t, revisions, backing.revisions[spaceOne])
			require.Len(t, backing.signals, signals)
		})
	}
}

func TestChangesAreSignalsNeverFacts(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	ctx := context.Background()
	key := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")

	require.NoError(t, store.Items.Set(ctx, key, itemsOf(subject.KindBadge, `{"text":"X"}`)))
	require.NoError(t, store.Items.Clear(ctx, key))
	require.NoError(t, store.Removing.DeleteTarget(ctx, spaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f2"}))
	require.NoError(t, store.Revisions.CloseSpace(ctx, spaceTwo))
	require.NoError(t, store.Removing.DeleteExtension(ctx, gitOwner))

	require.Zero(t, backing.emitted)
	require.NotEmpty(t, backing.signals)
	for _, sig := range backing.signals {
		require.Equal(t, event.DecorationsChanged, sig.Name)
	}
}
