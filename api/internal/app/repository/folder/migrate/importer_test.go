package migrate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/migrate"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func ownedImport(
	t *testing.T,
	id string,
	parent string,
) domainfolder.Folder {
	t.Helper()
	made, err := domainfolder.New(id, fixture.Space, fixture.Owner(t), id+"-key")
	require.NoError(t, err)
	made.Parent = parent
	made.Path = fixture.RepoPath
	return made
}

func TestImporter_CarriesPlacementAllocationAndImage(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	importer := migrate.NewImporter(repo)
	image := []byte("an image")
	require.NoError(t, importer.Import(ctx, migrate.Imported{Folder: ownedImport(t, "repo", fixture.NoParent)}))

	err := importer.Import(ctx, migrate.Imported{
		Folder:     ownedImport(t, "wt", "repo"),
		Allocation: fixture.RepoPath,
		Image:      image,
	})

	require.NoError(t, err)
	got, err := repo.Tree(ctx, fixture.Space)
	require.NoError(t, err)
	stored, found := got.Tree.Folder("wt")
	require.True(t, found)
	assert.Equal(t, "repo", stored.Parent)
	assert.NotEmpty(t, stored.Style.Icon)
	icon, err := repo.Icon(ctx, fixture.Space, "wt")
	require.NoError(t, err)
	assert.Equal(t, image, icon)
	allocated, err := repo.Allocated(ctx, fixture.Space, fixture.Extension, fixture.RepoPath)
	require.NoError(t, err)
	assert.True(t, allocated)
}

func TestImporter_ASecondRunChangesNothing(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	importer := migrate.NewImporter(repo)
	write := migrate.Imported{Folder: ownedImport(t, "wt", fixture.NoParent), Allocation: fixture.RepoPath}
	require.NoError(t, importer.Import(ctx, write))
	first, err := repo.Tree(ctx, fixture.Space)
	require.NoError(t, err)

	require.NoError(t, importer.Import(ctx, write))

	second, err := repo.Tree(ctx, fixture.Space)
	require.NoError(t, err)
	assert.Equal(t, first.Tree.Folders(), second.Tree.Folders())
}

func TestImporter_RefusesAFolderWhoseParentIsMissing(t *testing.T) {
	importer := migrate.NewImporter(fixture.Open(t))

	err := importer.Import(context.Background(), migrate.Imported{Folder: ownedImport(t, "wt", "ghost")})

	assert.Error(t, err)
}
