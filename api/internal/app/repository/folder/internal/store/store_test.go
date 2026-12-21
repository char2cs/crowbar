package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

func TestNew_IsRepeatable(t *testing.T) {
	f := Open(t)

	_, err := store.New(context.Background(), f.DB)

	assert.NoError(t, err)
}

func TestPurge_RemovesOnlyTheSpacesRows(t *testing.T) {
	f := Open(t)
	ctx := context.Background()
	kept := ledger.NewAggregate("other")
	require.NoError(t, f.Project(t, ledger.NewAggregate(TestSpace), withImage(t, "sha-1"), 1))
	require.NoError(t, f.Project(t, kept, kept, 1))

	require.NoError(t, f.Store.Purge(ctx, TestSpace))

	snapshot, err := f.Store.Get(ctx, TestSpace)
	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
	assert.Zero(t, snapshot.Rev)
	refs, err := f.Store.IconRefs(ctx)
	require.NoError(t, err)
	assert.Empty(t, refs)
	other, err := f.Store.Get(ctx, "other")
	require.NoError(t, err)
	assert.EqualValues(t, 1, other.Rev)
}

func withImage(
	t *testing.T,
	ref string,
) ledger.Aggregate {
	t.Helper()
	pictured := UserFolder(t, "pictured")
	pictured.Style.Icon = "image:" + ref
	return AggregateOf(t, pictured)
}
