package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestClear(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, itemsOf(decoration.KindBadge, `{}`)))

	require.NoError(t, store.Clear(context.Background(), key))

	require.Empty(t, backing.entries)
	require.Len(t, backing.signals, 2)
	require.Equal(t, event.Signal{Name: event.DecorationsChanged, Target: spaceOne, Revision: 2}, backing.signals[1])
}

func TestClearMissingEntryIsNotAChange(t *testing.T) {
	store, backing := newStore()

	err := store.Clear(context.Background(), keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges"))

	require.NoError(t, err)
	require.Empty(t, backing.signals)
	require.Zero(t, backing.revisions[spaceOne])
}

func TestClearRejectsInvalidKey(t *testing.T) {
	store, _ := newStore()

	err := store.Clear(context.Background(), keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.unknown"))

	require.ErrorIs(t, err, fault.ErrInvalid)
}
