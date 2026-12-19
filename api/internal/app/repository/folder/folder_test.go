package folder_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestTree_CarriesFolderRevsTheSpaceRevAndTheBusOffset(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	empty, err := repo.Tree(ctx, fixture.Space)
	require.NoError(t, err)
	assert.Empty(t, empty.Tree.Folders())
	assert.Zero(t, empty.Rev)

	_, err = repo.Create(ctx, fixture.Space, "u-a", fixture.NoParent, "A", 0)
	require.NoError(t, err)
	_, err = repo.Rename(ctx, fixture.Space, "u-a", "Renamed")
	require.NoError(t, err)
	first, err := repo.Tree(ctx, fixture.Space)
	require.NoError(t, err)
	_, err = repo.Create(ctx, fixture.Space, "u-b", fixture.NoParent, "B", 1)
	require.NoError(t, err)

	second, err := repo.Tree(ctx, fixture.Space)

	require.NoError(t, err)
	stored, found := second.Tree.Folder("u-a")
	require.True(t, found)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Equal(t, first.Rev+1, second.Rev)
	assert.Greater(t, second.Offset, first.Offset)
}

func TestTree_SpacesAreIndependent(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	_, err := repo.Create(ctx, fixture.Space, "u-a", fixture.NoParent, "A", 0)
	require.NoError(t, err)

	snapshot, err := repo.Tree(ctx, fixture.Other)

	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
}

func TestEditor_RefusesWhatTheTreeRefuses(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	_, err := repo.Create(ctx, fixture.Space, "u-a", fixture.NoParent, "A", 0)
	require.NoError(t, err)

	_, err = repo.Move(ctx, fixture.Space, "u-a", "u-a", 0, fixture.Idle{})

	assert.Error(t, err)
}

func TestPlacements_ReadWhatPlaceWrote(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	_, err := repo.Create(ctx, fixture.Space, "u-a", fixture.NoParent, "A", 0)
	require.NoError(t, err)
	require.NoError(t, repo.Place(ctx, fixture.Space, "t1", domainfolder.Placement{Folder: "u-a"}, fixture.Idle{}))
	require.NoError(t, repo.Place(ctx, fixture.Space, "t2", domainfolder.Placement{Folder: "u-a"}, fixture.Idle{}))

	one, found, err := repo.Placement(ctx, fixture.Space, "t1")
	require.NoError(t, err)
	_, missing, err := repo.Placement(ctx, fixture.Space, "t9")
	require.NoError(t, err)
	many, err := repo.Placements(ctx, fixture.Space, []domain.ThreadID{"t1", "t2", "t9"})
	require.NoError(t, err)
	orphans, err := repo.RowsWithoutThread(ctx, fixture.Space, []domain.ThreadID{"t2"})
	require.NoError(t, err)

	assert.True(t, found)
	assert.Equal(t, "u-a", one.Folder)
	assert.False(t, missing)
	assert.Len(t, many, 2)
	assert.Equal(t, []domain.ThreadID{"t1"}, orphans)

	require.NoError(t, repo.Drop(ctx, fixture.Space, "t1", fixture.Idle{}))
	_, found, err = repo.Placement(ctx, fixture.Space, "t1")
	require.NoError(t, err)
	assert.False(t, found)
}

func TestFolderLookups_ResolveByPathAndNearestOwner(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	fixture.Upsert(t, repo, "repo")
	_, err := repo.Create(ctx, fixture.Space, "u-a", fixture.NoParent, "A", 0)
	require.NoError(t, err)

	byPath, found, err := repo.FolderByPath(ctx, fixture.Space, fixture.RepoPath)
	require.NoError(t, err)
	_, absent, err := repo.FolderByPath(ctx, fixture.Space, "/nowhere")
	require.NoError(t, err)
	byID, byIDFound, err := repo.Folder(ctx, fixture.Space, "repo")
	require.NoError(t, err)
	_, byIDAbsent, err := repo.Folder(ctx, fixture.Space, "nowhere")
	require.NoError(t, err)
	nearest, owned, err := repo.NearestOwned(ctx, fixture.Space, "repo")
	require.NoError(t, err)
	_, userOwned, err := repo.NearestOwned(ctx, fixture.Space, "u-a")
	require.NoError(t, err)

	assert.True(t, found)
	assert.Equal(t, "repo", byPath.ID)
	assert.False(t, absent)
	assert.True(t, byIDFound)
	assert.Equal(t, "repo", byID.ID)
	assert.False(t, byIDAbsent)
	assert.True(t, owned)
	assert.Equal(t, "repo", nearest.ID)
	assert.False(t, userOwned)
}

func TestAllocation_IsDurableIdempotentAndChecked(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)

	first, err := repo.Allocate(ctx, fixture.Space, fixture.Extension, "feat", "call-1")
	require.NoError(t, err)
	replay, err := repo.Allocate(ctx, fixture.Space, fixture.Extension, "feat", "call-1")
	require.NoError(t, err)
	require.NoError(t, repo.RegisterAllocation(ctx, fixture.Space, fixture.Extension, "/imported/wt"))

	mine, err := repo.Allocated(ctx, fixture.Space, fixture.Extension, first)
	require.NoError(t, err)
	imported, err := repo.Allocated(ctx, fixture.Space, fixture.Extension, "/imported/wt")
	require.NoError(t, err)
	foreign, err := repo.Allocated(ctx, fixture.Space, "flow", first)
	require.NoError(t, err)

	assert.Equal(t, first, replay)
	assert.Equal(t, filepath.Join(fixture.Home, "spaces", fixture.Space, fixture.Extension)+"/feat.1", first)
	assert.True(t, mine)
	assert.True(t, imported)
	assert.False(t, foreign)
}

func TestIgnore_StoresPatternsPerFolderAndDropsThemOnDetach(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	fixture.Upsert(t, repo, "repo")

	_, err := repo.SetIgnorePatterns(ctx, ignore.IgnoreSet{
		Space:    fixture.Space,
		Owner:    fixture.Owner(t),
		ID:       "repo",
		Patterns: []string{"build/"},
		Paths:    fixture.Allowed{fixture.RepoPath: true},
	})
	require.NoError(t, err)
	patterns, err := repo.IgnorePatterns(ctx, fixture.Space)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"repo": {"build/"}}, patterns)

	_, err = repo.Detach(ctx, fixture.Space, "repo")
	require.NoError(t, err)
	patterns, err = repo.IgnorePatterns(ctx, fixture.Space)
	require.NoError(t, err)
	assert.Empty(t, patterns)
}

func TestForget_RemovesTheSpaceAndKeepsTheOthers(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	for _, name := range []string{fixture.Space, fixture.Other} {
		_, err := repo.Create(ctx, name, name+"-u", fixture.NoParent, "U", 0)
		require.NoError(t, err)
		require.NoError(t, repo.Place(ctx, name, "t-"+domain.ThreadID(name), domainfolder.Placement{Folder: name + "-u"}, fixture.Idle{}))
	}

	require.NoError(t, repo.Forget(ctx, fixture.Space))

	gone, err := repo.Tree(ctx, fixture.Space)
	require.NoError(t, err)
	kept, err := repo.Tree(ctx, fixture.Other)
	require.NoError(t, err)
	assert.Empty(t, gone.Tree.Folders())
	assert.Empty(t, gone.Tree.Placements())
	assert.Len(t, kept.Tree.Folders(), 1)
	assert.Len(t, kept.Tree.Placements(), 1)
}

func TestIcon_ServesTheStoredImageOfAnOwnedFolder(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	fixture.Upsert(t, repo, "with-image")
	fixture.Upsert(t, repo, "without-image")
	image := []byte("png bytes")
	_, err := repo.PutIcon(ctx, fixture.Space, fixture.Owner(t), "with-image", image)
	require.NoError(t, err)

	tests := []struct {
		name      string
		space     string
		id        string
		wantImage []byte
		wantErr   error
	}{
		{name: "folder with an image", space: fixture.Space, id: "with-image", wantImage: image},
		{name: "folder without an image", space: fixture.Space, id: "without-image", wantErr: problem.ErrNotFound},
		{name: "unknown folder", space: fixture.Space, id: "missing", wantErr: problem.ErrNotFound},
		{name: "folder of another Space", space: fixture.Other, id: "with-image", wantErr: problem.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.Icon(ctx, tt.space, tt.id)

			requireIconError(t, tt.wantErr, err)
			assert.Equal(t, tt.wantImage, got)
		})
	}
}

func requireIconError(
	t *testing.T,
	want error,
	got error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, got)
		return
	}
	require.ErrorIs(t, got, want)
}
