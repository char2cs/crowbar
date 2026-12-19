package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func ownedImport(
	t *testing.T,
	id string,
	parent string,
) domainfolder.Folder {
	t.Helper()
	made, err := domainfolder.New(id, space, owner(t), id+"-key")
	require.NoError(t, err)
	made.Parent = parent
	made.Path = repoPath
	return made
}

func TestImporter_CarriesPlacementAllocationAndImage(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	importer := folder.NewImporter(repo)
	image := []byte("an image")
	require.NoError(t, importer.Import(ctx, folder.Imported{Folder: ownedImport(t, "repo", noParent)}))

	err := importer.Import(ctx, folder.Imported{
		Folder:     ownedImport(t, "wt", "repo"),
		Allocation: repoPath,
		Image:      image,
	})

	require.NoError(t, err)
	got, err := repo.Tree(ctx, space)
	require.NoError(t, err)
	stored, found := got.Tree.Folder("wt")
	require.True(t, found)
	assert.Equal(t, "repo", stored.Parent)
	assert.NotEmpty(t, stored.Style.Icon)
	icon, err := repo.Icon(ctx, space, "wt")
	require.NoError(t, err)
	assert.Equal(t, image, icon)
	allocated, err := repo.Allocated(ctx, space, extensionName, repoPath)
	require.NoError(t, err)
	assert.True(t, allocated)
}

func TestImporter_ASecondRunChangesNothing(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	importer := folder.NewImporter(repo)
	write := folder.Imported{Folder: ownedImport(t, "wt", noParent), Allocation: repoPath}
	require.NoError(t, importer.Import(ctx, write))
	first, err := repo.Tree(ctx, space)
	require.NoError(t, err)

	require.NoError(t, importer.Import(ctx, write))

	second, err := repo.Tree(ctx, space)
	require.NoError(t, err)
	assert.Equal(t, first.Tree.Folders(), second.Tree.Folders())
}

func TestImporter_RefusesAFolderWhoseParentIsMissing(t *testing.T) {
	importer := folder.NewImporter(open(t))

	err := importer.Import(context.Background(), folder.Imported{Folder: ownedImport(t, "wt", "ghost")})

	assert.Error(t, err)
}
