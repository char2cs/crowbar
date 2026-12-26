package query_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestTree_CarriesFolderRevsTheSpaceRevAndTheBusOffset(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	empty, err := repo.Tree(ctx, Space)
	require.NoError(t, err)
	assert.Empty(t, empty.Tree.Folders())
	assert.Zero(t, empty.Rev)

	_, err = repo.Create(ctx, Space, "u-a", NoParent, "A", 0)
	require.NoError(t, err)
	_, err = repo.Rename(ctx, Space, "u-a", "Renamed")
	require.NoError(t, err)
	first, err := repo.Tree(ctx, Space)
	require.NoError(t, err)
	_, err = repo.Create(ctx, Space, "u-b", NoParent, "B", 1)
	require.NoError(t, err)

	second, err := repo.Tree(ctx, Space)

	require.NoError(t, err)
	stored, found := second.Tree.Folder("u-a")
	require.True(t, found)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Equal(t, first.Rev+1, second.Rev)
	assert.Greater(t, second.Offset, first.Offset)
}

func TestTree_SpacesAreIndependent(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	_, err := repo.Create(ctx, Space, "u-a", NoParent, "A", 0)
	require.NoError(t, err)

	snapshot, err := repo.Tree(ctx, Other)

	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
}

func TestEditor_RefusesWhatTheTreeRefuses(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	_, err := repo.Create(ctx, Space, "u-a", NoParent, "A", 0)
	require.NoError(t, err)

	_, err = repo.Move(ctx, Space, "u-a", "u-a", 0, Idle{})

	assert.Error(t, err)
}

func TestPlacements_ReadWhatPlaceWrote(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	_, err := repo.Create(ctx, Space, "u-a", NoParent, "A", 0)
	require.NoError(t, err)
	require.NoError(t, repo.Place(ctx, Space, "t1", domainfolder.Placement{Folder: "u-a"}, Idle{}))
	require.NoError(t, repo.Place(ctx, Space, "t2", domainfolder.Placement{Folder: "u-a"}, Idle{}))

	one, found, err := repo.Placement(ctx, Space, "t1")
	require.NoError(t, err)
	_, missing, err := repo.Placement(ctx, Space, "t9")
	require.NoError(t, err)
	many, err := repo.Placements(ctx, Space, []thread.ID{"t1", "t2", "t9"})
	require.NoError(t, err)
	orphans, err := repo.RowsWithoutThread(ctx, Space, []thread.ID{"t2"})
	require.NoError(t, err)

	assert.True(t, found)
	assert.Equal(t, "u-a", one.Folder)
	assert.False(t, missing)
	assert.Len(t, many, 2)
	assert.Equal(t, []thread.ID{"t1"}, orphans)

	require.NoError(t, repo.Drop(ctx, Space, "t1", Idle{}))
	_, found, err = repo.Placement(ctx, Space, "t1")
	require.NoError(t, err)
	assert.False(t, found)
}

func TestFolderLookups_ResolveByPathAndNearestOwner(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	Upsert(t, repo, "repo")
	_, err := repo.Create(ctx, Space, "u-a", NoParent, "A", 0)
	require.NoError(t, err)

	byPath, found, err := repo.FolderByPath(ctx, Space, RepoPath)
	require.NoError(t, err)
	_, absent, err := repo.FolderByPath(ctx, Space, "/nowhere")
	require.NoError(t, err)
	byID, byIDFound, err := repo.Folder(ctx, Space, "repo")
	require.NoError(t, err)
	_, byIDAbsent, err := repo.Folder(ctx, Space, "nowhere")
	require.NoError(t, err)
	nearest, owned, err := repo.NearestOwned(ctx, Space, "repo")
	require.NoError(t, err)
	_, userOwned, err := repo.NearestOwned(ctx, Space, "u-a")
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
	repo := Open(t, Roots{})

	first, err := repo.Allocate(ctx, Space, Extension, "feat", "call-1")
	require.NoError(t, err)
	replay, err := repo.Allocate(ctx, Space, Extension, "feat", "call-1")
	require.NoError(t, err)
	require.NoError(t, repo.RegisterAllocation(ctx, Space, Extension, "/imported/wt"))

	mine, err := repo.Allocated(ctx, Space, Extension, first)
	require.NoError(t, err)
	imported, err := repo.Allocated(ctx, Space, Extension, "/imported/wt")
	require.NoError(t, err)
	foreign, err := repo.Allocated(ctx, Space, "flow", first)
	require.NoError(t, err)

	assert.Equal(t, first, replay)
	assert.Equal(t, filepath.Join(Home, "spaces", Space, Extension)+"/feat.1", first)
	assert.True(t, mine)
	assert.True(t, imported)
	assert.False(t, foreign)
}

func TestIgnore_StoresPatternsPerFolderAndDropsThemOnDetach(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	Upsert(t, repo, "repo")

	_, err := repo.SetIgnorePatterns(ctx, ignore.Set{
		Space:    Space,
		Owner:    Owner(t),
		ID:       "repo",
		Patterns: []string{"build/"},
		Paths:    Allowed{RepoPath: true},
	})
	require.NoError(t, err)
	patterns, err := repo.IgnorePatterns(ctx, Space)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"repo": {"build/"}}, patterns)

	_, err = repo.Detach(ctx, Space, "repo")
	require.NoError(t, err)
	patterns, err = repo.IgnorePatterns(ctx, Space)
	require.NoError(t, err)
	assert.Empty(t, patterns)
}

func TestForget_RemovesTheSpaceAndKeepsTheOthers(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	for _, name := range []string{Space, Other} {
		_, err := repo.Create(ctx, name, name+"-u", NoParent, "U", 0)
		require.NoError(t, err)
		require.NoError(t, repo.Place(ctx, name, "t-"+thread.ID(name), domainfolder.Placement{Folder: name + "-u"}, Idle{}))
	}

	require.NoError(t, repo.Forget(ctx, Space))

	gone, err := repo.Tree(ctx, Space)
	require.NoError(t, err)
	kept, err := repo.Tree(ctx, Other)
	require.NoError(t, err)
	assert.Empty(t, gone.Tree.Folders())
	assert.Empty(t, gone.Tree.Placements())
	assert.Len(t, kept.Tree.Folders(), 1)
	assert.Len(t, kept.Tree.Placements(), 1)
}

func TestIcon_ServesTheStoredImageOfAnOwnedFolder(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	Upsert(t, repo, "with-image")
	Upsert(t, repo, "without-image")
	image := []byte("png bytes")
	_, err := repo.PutIcon(ctx, Space, Owner(t), "with-image", image)
	require.NoError(t, err)

	tests := []struct {
		name      string
		space     string
		id        string
		wantImage []byte
		wantErr   error
	}{
		{name: "folder with an image", space: Space, id: "with-image", wantImage: image},
		{name: "folder without an image", space: Space, id: "without-image", wantErr: problem.ErrNotFound},
		{name: "unknown folder", space: Space, id: "missing", wantErr: problem.ErrNotFound},
		{name: "folder of another Space", space: Other, id: "with-image", wantErr: problem.ErrNotFound},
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

func TestFolderLookups_ReadOneFolderAndItsIgnorePatterns(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	Upsert(t, repo, "repo")
	_, err := repo.SetIgnorePatterns(ctx, ignore.Set{Space: Space, Owner: Owner(t), ID: "repo", Patterns: []string{"*.log"}, Paths: Allowed{RepoPath: true}})
	require.NoError(t, err)

	held, found, err := repo.Folder(ctx, Space, "repo")
	require.NoError(t, err)
	_, elsewhere, err := repo.Folder(ctx, "other", "repo")
	require.NoError(t, err)
	patterns, err := repo.IgnorePatternsOf(ctx, "repo")
	require.NoError(t, err)

	assert.True(t, found)
	assert.Equal(t, "repo", held.ID)
	assert.False(t, elsewhere)
	assert.Equal(t, []string{"*.log"}, patterns)
}
