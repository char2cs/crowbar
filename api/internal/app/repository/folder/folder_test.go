package folder_test

import (
	"context"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_BuildsEveryRoleOverOneStore(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{Space: SpaceRoot})

	_, err := repo.Create(ctx, Space, "u-a", "", "A", 0)
	require.NoError(t, err)

	snapshot, err := repo.Tree(ctx, Space)
	require.NoError(t, err)
	assert.Len(t, snapshot.Tree.Folders(), 1)
	root, err := repo.Access.Terminal.SpaceRoot(ctx, Space)
	require.NoError(t, err)
	assert.Equal(t, SpaceRoot, root)
	folderID, err := repo.Agent.Folders.FolderOf(ctx, "nobody")
	require.NoError(t, err)
	assert.Empty(t, folderID)
}

func TestNew_KeepsFewIdleGoroutines(t *testing.T) {
	before := runtime.NumGoroutine()

	Open(t, Roots{Space: SpaceRoot})

	assert.Less(t, runtime.NumGoroutine()-before, 50)
}
