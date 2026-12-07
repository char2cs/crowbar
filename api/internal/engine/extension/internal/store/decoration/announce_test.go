package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestChangesAreWrittenThroughTheEmitterInTheSameTransaction(t *testing.T) {
	tests := []struct {
		name string
		run  func(store *decoration.Store) error
	}{
		{"set", func(store *decoration.Store) error {
			return store.Set(context.Background(), keyOf(other, spaceOne, decoration.TargetFolder, "f9", "row.badges"), itemsOf(decoration.KindBadge, `{}`))
		}},
		{"clear", func(store *decoration.Store) error {
			return store.Clear(context.Background(), keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges"))
		}},
		{"delete target", func(store *decoration.Store) error {
			return store.DeleteTarget(context.Background(), spaceOne, decoration.Target{Kind: decoration.TargetFolder, ID: "f1"})
		}},
		{"close space", func(store *decoration.Store) error {
			return store.CloseSpace(context.Background(), spaceOne)
		}},
		{"delete extension", func(store *decoration.Store) error {
			return store.DeleteExtension(context.Background(), gitOwner)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			seed(t, store)
			entries := len(backing.entries)
			revisions := backing.revisions[spaceOne]
			facts := len(backing.facts)
			backing.emitErr = errEmit

			err := tt.run(store)

			require.ErrorIs(t, err, errEmit)
			require.Len(t, backing.entries, entries)
			require.Equal(t, revisions, backing.revisions[spaceOne])
			require.Len(t, backing.facts, facts)
		})
	}
}
