package migrate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/migrate"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func ownedImport(
	t *testing.T,
	id string,
	parent string,
) domainfolder.Folder {
	t.Helper()
	made, err := domainfolder.New(id, Space, Owner(t), id+"-key")
	require.NoError(t, err)
	made.Parent = parent
	made.Path = RepoPath
	return made
}

func TestImporter_CarriesPlacementAllocationAndImage(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	importer := repo.Migration
	image := []byte("an image")
	require.NoError(t, importer.Import(ctx, migrate.Imported{Folder: ownedImport(t, "repo", NoParent)}))

	err := importer.Import(ctx, migrate.Imported{
		Folder:     ownedImport(t, "wt", "repo"),
		Allocation: RepoPath,
		Image:      image,
	})

	require.NoError(t, err)
	got, err := repo.Tree(ctx, Space)
	require.NoError(t, err)
	stored, found := got.Tree.Folder("wt")
	require.True(t, found)
	assert.Equal(t, "repo", stored.Parent)
	assert.NotEmpty(t, stored.Style.Icon)
	icon, err := repo.Icon(ctx, Space, "wt")
	require.NoError(t, err)
	assert.Equal(t, image, icon)
	allocated, err := repo.Allocated(ctx, Space, Extension, RepoPath)
	require.NoError(t, err)
	assert.True(t, allocated)
}

func TestImporter_ASecondRunChangesNothing(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	importer := repo.Migration
	write := migrate.Imported{Folder: ownedImport(t, "wt", NoParent), Allocation: RepoPath}
	require.NoError(t, importer.Import(ctx, write))
	first, err := repo.Tree(ctx, Space)
	require.NoError(t, err)

	require.NoError(t, importer.Import(ctx, write))

	second, err := repo.Tree(ctx, Space)
	require.NoError(t, err)
	assert.Equal(t, first.Tree.Folders(), second.Tree.Folders())
}

func TestImporter_RefusesAFolderWhoseParentIsMissing(t *testing.T) {
	importer := Open(t, Roots{}).Migration

	err := importer.Import(context.Background(), migrate.Imported{Folder: ownedImport(t, "wt", "ghost")})

	assert.Error(t, err)
}
