package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestFileBadgesNeverPushOutRowItems(t *testing.T) {
	store, backing := newStore()
	fill(backing, decoration.TargetFile, "row.badges", quota.MaxDecorationsPerFileKind)
	require.Error(t, store.Set(context.Background(), keyOf(gitOwner, spaceOne, decoration.TargetFile, "extra", "row.badges"), itemsOf(decoration.KindBadge, `{}`)))

	subtitle := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.subtitle")
	require.NoError(t, store.Set(context.Background(), subtitle, itemsOf(decoration.KindSubtitle, `{}`)))

	require.Contains(t, backing.entries, subtitle)
	require.Len(t, backing.entries, quota.MaxDecorationsPerFileKind+1)
}
