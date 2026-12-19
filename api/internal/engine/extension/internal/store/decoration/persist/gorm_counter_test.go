package persist_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func seedFiles(
	t *testing.T,
	g gormRig,
	count int,
) {
	t.Helper()
	seeded := make([]persisted.EntryRecord, count)
	for i := range seeded {
		seeded[i] = persisted.EntryRecord{
			Owner:      GitOwner.String(),
			Space:      SpaceOne,
			TargetKind: string(subject.TargetFile),
			TargetID:   fmt.Sprint(i),
			Surface:    "row.badges",
			Items:      []byte(`[]`),
		}
	}
	require.NoError(t, g.Db.CreateInBatches(seeded, 100).Error)
}

func TestGormCountsPerOwnerAndClass(t *testing.T) {
	g := NewGormRig(t)
	g.Set(t, Badge(GitOwner, "folder"), `{}`)
	seedFiles(t, g, ceiling.MaxDecorationsPerFileKind)
	items := ItemsOf(facet.KindBadge, `{}`)

	over := g.Store.Set(context.Background(), fileKey(GitOwner, "extra"), items)
	otherOwner := g.Store.Set(context.Background(), fileKey(Other, "extra"), items)
	folder := g.Store.Set(context.Background(), Badge(GitOwner, "second-folder"), items)

	require.ErrorIs(t, over, ceiling.ErrFull)
	require.NoError(t, otherOwner)
	require.NoError(t, folder)
}
