package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestChangesAreSignalledOnlyAfterTheyCommit(t *testing.T) {
	tests := []struct {
		name string
		run  func(store *decoration.Store) error
	}{
		{"set", func(store *decoration.Store) error {
			return store.Set(context.Background(), decorationtest.KeyOf(decorationtest.Other, decorationtest.SpaceOne, subject.TargetFolder, "f9", "row.badges"), decorationtest.ItemsOf(facet.KindBadge, `{}`))
		}},
		{"clear", func(store *decoration.Store) error {
			return store.Clear(context.Background(), decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"))
		}},
		{"delete target", func(store *decoration.Store) error {
			return store.DeleteTarget(context.Background(), decorationtest.SpaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f1"})
		}},
		{"close space", func(store *decoration.Store) error {
			return store.CloseSpace(context.Background(), decorationtest.SpaceOne)
		}},
		{"delete extension", func(store *decoration.Store) error {
			return store.DeleteExtension(context.Background(), decorationtest.GitOwner)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := decorationtest.NewStore()
			seed(t, store)
			entries := len(backing.Entries)
			revisions := backing.Revisions[decorationtest.SpaceOne]
			signals := len(backing.Signals)
			backing.CommitErr = errCommit

			err := tt.run(store)

			require.ErrorIs(t, err, errCommit)
			require.Len(t, backing.Entries, entries)
			require.Equal(t, revisions, backing.Revisions[decorationtest.SpaceOne])
			require.Len(t, backing.Signals, signals)
		})
	}
}

func TestChangesAreSignalsNeverFacts(t *testing.T) {
	store, backing := decorationtest.NewStore()
	seed(t, store)
	ctx := context.Background()
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges")

	require.NoError(t, store.Set(ctx, key, decorationtest.ItemsOf(facet.KindBadge, `{"text":"X"}`)))
	require.NoError(t, store.Clear(ctx, key))
	require.NoError(t, store.DeleteTarget(ctx, decorationtest.SpaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f2"}))
	require.NoError(t, store.CloseSpace(ctx, decorationtest.SpaceTwo))
	require.NoError(t, store.DeleteExtension(ctx, decorationtest.GitOwner))

	require.Zero(t, backing.Emitted)
	require.NotEmpty(t, backing.Signals)
	for _, sig := range backing.Signals {
		require.Equal(t, event.DecorationsChanged, sig.Name)
	}
}
