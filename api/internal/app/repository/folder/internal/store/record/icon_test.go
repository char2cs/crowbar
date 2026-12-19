package record_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestIconRow_ListsEachImageOnceAndForgetsReplacedIcons(t *testing.T) {
	f := spy.Open(t)
	ctx := context.Background()
	tree := domaintree.Empty(spy.TestSpace)
	for name, icon := range map[string]string{"a": "image:sha-b", "b": "image:sha-b", "c": "image:sha-a", "d": "folder"} {
		created := spy.UserFolder(t, name)
		created.Style.Icon = icon
		var err error
		tree, err = tree.InsertFolder(created, 0)
		require.NoError(t, err)
	}
	filled := ledger.NewAggregate(spy.TestSpace).WithTree(tree)
	require.NoError(t, f.Project(t, ledger.NewAggregate(spy.TestSpace), filled, 1))

	refs, err := f.Store.IconRefs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"sha-a", "sha-b"}, refs)

	restyled := filled
	restyled.Folders = append([]record.FolderRecord(nil), filled.Folders...)
	for i := range restyled.Folders {
		restyled.Folders[i].Icon = "emoji"
		restyled.Folders[i].Rev++
	}
	require.NoError(t, f.Project(t, filled, restyled, 2))
	refs, err = f.Store.IconRefs(ctx)
	require.NoError(t, err)
	assert.Empty(t, refs)
}
