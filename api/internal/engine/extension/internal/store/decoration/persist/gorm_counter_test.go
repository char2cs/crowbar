package persist_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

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

	over := g.store.Set(context.Background(), fileKey(gitOwner, "extra"), items)
	otherOwner := g.store.Set(context.Background(), fileKey(other, "extra"), items)
	folder := g.store.Set(context.Background(), badge(gitOwner, "second-folder"), items)

	require.ErrorIs(t, over, ceiling.ErrFull)
	require.NoError(t, otherOwner)
	require.NoError(t, folder)
}

func TestGormAdmitsANewEntryWithoutCountingTheEntries(t *testing.T) {
	g := newGormRig(t)
	g.set(t, fileKey(gitOwner, "first"), `{}`)
	var statements []string
	capture := func(tx *gorm.DB) {
		statements = append(statements, strings.ToLower(tx.Statement.SQL.String()))
	}
	require.NoError(t, g.db.Callback().Query().After("gorm:query").Register("capture", capture))
	require.NoError(t, g.db.Callback().Row().After("gorm:row").Register("capture", capture))

	g.set(t, fileKey(gitOwner, "second"), `{}`)

	require.NotEmpty(t, statements)
	for _, statement := range statements {
		require.NotContains(t, statement, "count(")
	}
}

func TestGormCountsFollowEveryWayAnEntryLeaves(t *testing.T) {
	g := newGormRig(t)
	seedFiles(t, g, quota.MaxDecorationsPerFileKind-1)
	items := itemsOf(subject.KindBadge, `{}`)
	ctx := context.Background()
	require.NoError(t, g.store.Set(ctx, fileKey(gitOwner, "last"), items))
	require.NoError(t, g.store.Set(ctx, fileKey(gitOwner, "last"), itemsOf(subject.KindBadge, `{"n":1}`)))
	require.ErrorIs(t, g.store.Set(ctx, fileKey(gitOwner, "over"), items), ceiling.ErrFull)

	require.NoError(t, g.store.Clear(ctx, fileKey(gitOwner, "last")))
	require.NoError(t, g.store.Set(ctx, fileKey(gitOwner, "over"), items))
	require.ErrorIs(t, g.store.Set(ctx, fileKey(gitOwner, "again"), items), ceiling.ErrFull)

	require.NoError(t, g.store.CloseSpace(ctx, spaceOne))
	require.NoError(t, g.store.Set(ctx, fileKey(gitOwner, "again"), items))
}
