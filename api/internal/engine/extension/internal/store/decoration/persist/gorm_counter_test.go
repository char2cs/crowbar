package persist_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist/persisttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func seedFiles(
	t *testing.T,
	g persisttest.GormRig,
	count int,
) {
	t.Helper()
	seeded := make([]persisted.EntryRecord, count)
	for i := range seeded {
		seeded[i] = persisted.EntryRecord{
			Owner:      decorationtest.GitOwner.String(),
			Space:      decorationtest.SpaceOne,
			TargetKind: string(subject.TargetFile),
			TargetID:   fmt.Sprint(i),
			Surface:    "row.badges",
			Items:      []byte(`[]`),
		}
	}
	require.NoError(t, g.Db.CreateInBatches(seeded, 100).Error)
}

func TestGormCountsPerOwnerAndClass(t *testing.T) {
	g := persisttest.NewGormRig(t)
	g.Set(t, persisttest.Badge(decorationtest.GitOwner, "folder"), `{}`)
	seedFiles(t, g, ceiling.MaxDecorationsPerFileKind)
	items := decorationtest.ItemsOf(facet.KindBadge, `{}`)

	over := g.Store.Set(context.Background(), fileKey(decorationtest.GitOwner, "extra"), items)
	otherOwner := g.Store.Set(context.Background(), fileKey(decorationtest.Other, "extra"), items)
	folder := g.Store.Set(context.Background(), persisttest.Badge(decorationtest.GitOwner, "second-folder"), items)

	require.ErrorIs(t, over, ceiling.ErrFull)
	require.NoError(t, otherOwner)
	require.NoError(t, folder)
}
