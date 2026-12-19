package folder_test

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

const (
	space         = "space-1"
	other         = "space-2"
	home          = "/h"
	extensionName = "git"
	repoPath      = "/src/crowbar"
	noParent      = ""
)

type allowed map[string]bool

func (a allowed) Allows(
	path string,
) bool {
	return a[path]
}

type idle struct{}

func (idle) IsWorking(
	_ thread.ID,
) bool {
	return false
}

func open(
	t *testing.T,
) *folder.Repository {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "folder.db")
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	blobs, err := blob.Open(filepath.Join(t.TempDir(), "blobs"))
	require.NoError(t, err)
	repo, err := folder.New(ctx, db, events, snapshots, blobs, home)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, repo.Close(ctx))
		closeStores(t, db, events, snapshots)
	})
	return repo
}

func closeStores(
	t *testing.T,
	db *gorm.DB,
	opened ...any,
) {
	t.Helper()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	for _, one := range opened {
		closeOne(t, one)
	}
}

func closeOne(
	t *testing.T,
	opened any,
) {
	t.Helper()
	closer, ok := opened.(io.Closer)
	if ok {
		require.NoError(t, closer.Close())
	}
}

func owner(
	t *testing.T,
) domainfolder.Owner {
	t.Helper()
	parsed, err := domainfolder.ParseOwner(extensionName)
	require.NoError(t, err)
	return parsed
}

func upsert(
	t *testing.T,
	repo *folder.Repository,
	id string,
) {
	t.Helper()
	_, err := repo.Upsert(context.Background(), folder.OwnerUpsert{
		Space: space,
		Owner: owner(t),
		Key:   id + "-key",
		ID:    id,
		Spec:  folder.OwnerSpec{Path: repoPath, State: domainfolder.Ready()},
		Paths: allowed{repoPath: true},
	})
	require.NoError(t, err)
}

func TestTree_CarriesFolderRevsTheSpaceRevAndTheBusOffset(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	empty, err := repo.Tree(ctx, space)
	require.NoError(t, err)
	assert.Empty(t, empty.Tree.Folders())
	assert.Zero(t, empty.Rev)

	_, err = repo.Create(ctx, space, "u-a", noParent, "A", 0)
	require.NoError(t, err)
	_, err = repo.Rename(ctx, space, "u-a", "Renamed")
	require.NoError(t, err)
	first, err := repo.Tree(ctx, space)
	require.NoError(t, err)
	_, err = repo.Create(ctx, space, "u-b", noParent, "B", 1)
	require.NoError(t, err)

	second, err := repo.Tree(ctx, space)

	require.NoError(t, err)
	stored, found := second.Tree.Folder("u-a")
	require.True(t, found)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Equal(t, first.Rev+1, second.Rev)
	assert.Greater(t, second.Offset, first.Offset)
}

func TestTree_SpacesAreIndependent(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	_, err := repo.Create(ctx, space, "u-a", noParent, "A", 0)
	require.NoError(t, err)

	snapshot, err := repo.Tree(ctx, other)

	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
}

func TestEditor_RefusesWhatTheTreeRefuses(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	_, err := repo.Create(ctx, space, "u-a", noParent, "A", 0)
	require.NoError(t, err)

	_, err = repo.Move(ctx, space, "u-a", "u-a", 0, idle{})

	assert.Error(t, err)
}

func TestPlacements_ReadWhatPlaceWrote(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	_, err := repo.Create(ctx, space, "u-a", noParent, "A", 0)
	require.NoError(t, err)
	require.NoError(t, repo.Place(ctx, space, "t1", domainfolder.Placement{Folder: "u-a"}, idle{}))
	require.NoError(t, repo.Place(ctx, space, "t2", domainfolder.Placement{Folder: "u-a"}, idle{}))

	one, found, err := repo.Placement(ctx, space, "t1")
	require.NoError(t, err)
	_, missing, err := repo.Placement(ctx, space, "t9")
	require.NoError(t, err)
	many, err := repo.Placements(ctx, space, []thread.ID{"t1", "t2", "t9"})
	require.NoError(t, err)
	orphans, err := repo.RowsWithoutThread(ctx, space, []thread.ID{"t2"})
	require.NoError(t, err)

	assert.True(t, found)
	assert.Equal(t, "u-a", one.Folder)
	assert.False(t, missing)
	assert.Len(t, many, 2)
	assert.Equal(t, []thread.ID{"t1"}, orphans)

	require.NoError(t, repo.Drop(ctx, space, "t1", idle{}))
	_, found, err = repo.Placement(ctx, space, "t1")
	require.NoError(t, err)
	assert.False(t, found)
}

func TestFolderLookups_ResolveByPathAndNearestOwner(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	upsert(t, repo, "repo")
	_, err := repo.Create(ctx, space, "u-a", noParent, "A", 0)
	require.NoError(t, err)

	byPath, found, err := repo.FolderByPath(ctx, space, repoPath)
	require.NoError(t, err)
	_, absent, err := repo.FolderByPath(ctx, space, "/nowhere")
	require.NoError(t, err)
	byID, byIDFound, err := repo.Folder(ctx, space, "repo")
	require.NoError(t, err)
	_, byIDAbsent, err := repo.Folder(ctx, space, "nowhere")
	require.NoError(t, err)
	nearest, owned, err := repo.NearestOwned(ctx, space, "repo")
	require.NoError(t, err)
	_, userOwned, err := repo.NearestOwned(ctx, space, "u-a")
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
	repo := open(t)

	first, err := repo.Allocate(ctx, space, extensionName, "feat", "call-1")
	require.NoError(t, err)
	replay, err := repo.Allocate(ctx, space, extensionName, "feat", "call-1")
	require.NoError(t, err)
	require.NoError(t, repo.RegisterAllocation(ctx, space, extensionName, "/imported/wt"))

	mine, err := repo.Allocated(ctx, space, extensionName, first)
	require.NoError(t, err)
	imported, err := repo.Allocated(ctx, space, extensionName, "/imported/wt")
	require.NoError(t, err)
	foreign, err := repo.Allocated(ctx, space, "flow", first)
	require.NoError(t, err)

	assert.Equal(t, first, replay)
	assert.Equal(t, filepath.Join(home, "spaces", space, extensionName)+"/feat.1", first)
	assert.True(t, mine)
	assert.True(t, imported)
	assert.False(t, foreign)
}

func TestIgnore_StoresPatternsPerFolderAndDropsThemOnDetach(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	upsert(t, repo, "repo")

	_, err := repo.SetIgnorePatterns(ctx, folder.IgnoreSet{
		Space:    space,
		Owner:    owner(t),
		ID:       "repo",
		Patterns: []string{"build/"},
		Paths:    allowed{repoPath: true},
	})
	require.NoError(t, err)
	patterns, err := repo.IgnorePatterns(ctx, space)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"repo": {"build/"}}, patterns)

	_, err = repo.Detach(ctx, space, "repo")
	require.NoError(t, err)
	patterns, err = repo.IgnorePatterns(ctx, space)
	require.NoError(t, err)
	assert.Empty(t, patterns)
}

func TestForget_RemovesTheSpaceAndKeepsTheOthers(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	for _, name := range []string{space, other} {
		_, err := repo.Create(ctx, name, name+"-u", noParent, "U", 0)
		require.NoError(t, err)
		require.NoError(t, repo.Place(ctx, name, "t-"+thread.ID(name), domainfolder.Placement{Folder: name + "-u"}, idle{}))
	}

	require.NoError(t, repo.Forget(ctx, space))

	gone, err := repo.Tree(ctx, space)
	require.NoError(t, err)
	kept, err := repo.Tree(ctx, other)
	require.NoError(t, err)
	assert.Empty(t, gone.Tree.Folders())
	assert.Empty(t, gone.Tree.Placements())
	assert.Len(t, kept.Tree.Folders(), 1)
	assert.Len(t, kept.Tree.Placements(), 1)
}
