package subject_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestFileBadgesNeverPushOutRowItems(t *testing.T) {
	store, backing := decorationtest.NewStore()
	decorationtest.Fill(backing, subject.TargetFile, "row.badges", ceiling.MaxDecorationsPerFileKind)
	require.Error(t, store.Set(context.Background(), decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFile, "extra", "row.badges"), decorationtest.ItemsOf(facet.KindBadge, `{}`)))

	subtitle := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.subtitle")
	require.NoError(t, store.Set(context.Background(), subtitle, decorationtest.ItemsOf(facet.KindSubtitle, `{}`)))

	require.Contains(t, backing.Entries, subtitle)
	require.Len(t, backing.Entries, ceiling.MaxDecorationsPerFileKind+1)
}
