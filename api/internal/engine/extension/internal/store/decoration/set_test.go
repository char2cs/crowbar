package decoration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func fill(
	backing *memory,
	kind decoration.TargetKind,
	surface string,
	count int,
) {
	for i := range count {
		key := keyOf(gitOwner, spaceOne, kind, fmt.Sprintf("t%d", i), surface)
		backing.entries[key] = decoration.Entry{Key: key, Items: json.RawMessage("[]")}
	}
}

func TestSetStoresAndStamps(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.subtitle")

	require.NoError(t, store.Set(context.Background(), key, itemsOf(decoration.KindSubtitle, `{"priority":0}`)))
	require.NoError(t, store.Set(context.Background(), key, itemsOf(decoration.KindSubtitle, `{"priority":1}`)))

	require.Equal(t, uint64(2), backing.entries[key].Revision)
	require.Len(t, backing.facts, 2)
	require.Equal(t, event.DecorationsChanged, backing.facts[1].Name)
	require.Equal(t, spaceOne, backing.facts[1].Space)
	change := changeOf(t, backing.facts[1])
	require.Equal(t, uint64(2), change.Revision)
	require.Len(t, change.Changed, 1)
	require.Equal(t, uint64(2), change.Changed[0].Revision)
}

func TestSetSamePayloadIsNotAChange(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, decoration.TargetThread, "t1", "thread.notices")
	items := itemsOf(decoration.KindNotice, `{"text":"x"}`)

	require.NoError(t, store.Set(context.Background(), key, items))
	require.NoError(t, store.Set(context.Background(), key, items))

	require.Equal(t, uint64(1), backing.revisions[spaceOne])
	require.Len(t, backing.facts, 1)
}

func TestSetRevisionIsPerSpace(t *testing.T) {
	store, backing := newStore()

	require.NoError(t, store.Set(context.Background(), keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges"), itemsOf(decoration.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), keyOf(gitOwner, spaceTwo, decoration.TargetFolder, "f2", "row.badges"), itemsOf(decoration.KindBadge, `{}`)))

	require.Equal(t, uint64(1), backing.revisions[spaceOne])
	require.Equal(t, uint64(1), backing.revisions[spaceTwo])
}

func TestSetEmptyItemsClears(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, itemsOf(decoration.KindBadge, `{}`)))

	require.NoError(t, store.Set(context.Background(), key, nil))

	require.Empty(t, backing.entries)
	require.Equal(t, uint64(2), backing.revisions[spaceOne])
}

func TestSetCaps(t *testing.T) {
	tests := []struct {
		name    string
		kind    decoration.TargetKind
		surface string
		item    decoration.Kind
		limit   int
		other   decoration.TargetKind
	}{
		{"folder and thread share a cap", decoration.TargetFolder, "row.badges", decoration.KindBadge, model.MaxDecorationsPerKind, decoration.TargetFile},
		{"file entries have their own cap", decoration.TargetFile, "row.badges", decoration.KindBadge, model.MaxDecorationsPerFileKind, decoration.TargetThread},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			fill(backing, tt.kind, tt.surface, tt.limit)

			overflow := keyOf(gitOwner, spaceOne, tt.kind, "overflow", tt.surface)
			err := store.Set(context.Background(), overflow, itemsOf(tt.item, `{}`))

			require.ErrorIs(t, err, model.ErrFull)
			require.Len(t, backing.entries, tt.limit)
			require.NotContains(t, backing.entries, overflow)

			sibling := keyOf(gitOwner, spaceOne, tt.other, "sibling", tt.surface)
			require.NoError(t, store.Set(context.Background(), sibling, itemsOf(tt.item, `{}`)))

			existing := keyOf(gitOwner, spaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), existing, itemsOf(tt.item, `{"text":"new"}`)))

			otherOwner := keyOf(other, spaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), otherOwner, itemsOf(tt.item, `{}`)))
		})
	}
}
