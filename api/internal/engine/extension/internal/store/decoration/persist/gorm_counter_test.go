package persist_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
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
			Owner:      gitOwner.String(),
			Space:      spaceOne,
			TargetKind: string(subject.TargetFile),
			TargetID:   fmt.Sprint(i),
			Surface:    "row.badges",
			Items:      []byte(`[]`),
		}
	}
	require.NoError(t, g.db.CreateInBatches(seeded, 100).Error)
}

func TestGormCountsPerOwnerAndClass(t *testing.T) {
	g := newGormRig(t)
	g.set(t, badge(gitOwner, "folder"), `{}`)
	seedFiles(t, g, quota.MaxDecorationsPerFileKind)
	items := itemsOf(subject.KindBadge, `{}`)

	over := g.store.Items.Set(context.Background(), fileKey(gitOwner, "extra"), items)
	otherOwner := g.store.Items.Set(context.Background(), fileKey(other, "extra"), items)
	folder := g.store.Items.Set(context.Background(), badge(gitOwner, "second-folder"), items)

	require.ErrorIs(t, over, ceiling.ErrFull)
	require.NoError(t, otherOwner)
	require.NoError(t, folder)
}
