package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestIconRow_ListsEachImageOnceAndForgetsReplacedIcons(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	tree := tree.Empty(testSpace)
	for name, icon := range map[string]string{"a": "image:sha-b", "b": "image:sha-b", "c": "image:sha-a", "d": "folder"} {
		created := userFolder(t, name)
		created.Style.Icon = icon
		var err error
		tree, err = tree.InsertFolder(created, 0)
		require.NoError(t, err)
	}
	filled := store.NewAggregate(testSpace).WithTree(tree)
	require.NoError(t, f.project(t, store.NewAggregate(testSpace), filled, 1))

	refs, err := f.store.IconRefs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"sha-a", "sha-b"}, refs)

	restyled := filled
	restyled.Folders = append([]store.FolderRecord(nil), filled.Folders...)
	for i := range restyled.Folders {
		restyled.Folders[i].Icon = "emoji"
		restyled.Folders[i].Rev++
	}
	require.NoError(t, f.project(t, filled, restyled, 2))
	refs, err = f.store.IconRefs(ctx)
	require.NoError(t, err)
	assert.Empty(t, refs)
}
