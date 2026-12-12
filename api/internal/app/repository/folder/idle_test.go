package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestIdle_NoThreadHoldsAMoveBack(t *testing.T) {
	ctx := context.Background()
	repo := seeded(t)

	err := folder.NewAgentPlacement(repo).Place(ctx, space, "t1", domainfolder.Placement{Folder: loose})

	require.NoError(t, err)
	parent, found, err := repo.Placement(ctx, space, "t1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, loose, parent.Folder)
	child, found, err := repo.Placement(ctx, space, "t2")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "t1", child.ParentThread.String())
}
