package agent_test

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Allowed map[string]bool

func (a Allowed) Allows(
	path string,
) bool {
	return a[path]
}

const Space = "space-1"

const Other = "space-2"

const Home = "/h"

const Extension = "git"

const RepoPath = "/src/crowbar"

const NoParent = ""

const InsideRepo = "u-in"

const Loose = "u-loose"

const RepoKey = "repo-key"

func Open(
	tb testing.TB,
	roots folder.Roots,
) *folder.Repository {
	tb.Helper()
	ctx := context.Background()
	path := filepath.Join(tb.TempDir(), "folder.db")
	db, err := sqlite.OpenDB(path)
	require.NoError(tb, err)
	events, err := eventstore.NewEventStore(path)
	require.NoError(tb, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(tb, err)
	blobs, err := blob.Open(filepath.Join(tb.TempDir(), "blobs"))
	require.NoError(tb, err)
	repo, err := folder.New(ctx, db, events, snapshots, blobs, Home, roots)
	require.NoError(tb, err)
	tb.Cleanup(func() {
		require.NoError(tb, repo.Close(ctx))
		closeStores(tb, db, events, snapshots)
	})
	return repo
}

func closeStores(
	tb testing.TB,
	db *gorm.DB,
	opened ...any,
) {
	tb.Helper()
	sqlDB, err := db.DB()
	require.NoError(tb, err)
	require.NoError(tb, sqlDB.Close())
	for _, one := range opened {
		closeOne(tb, one)
	}
}

func closeOne(
	tb testing.TB,
	opened any,
) {
	tb.Helper()
	closer, ok := opened.(io.Closer)
	if ok {
		require.NoError(tb, closer.Close())
	}
}

func Owner(
	tb testing.TB,
) domainfolder.Owner {
	tb.Helper()
	parsed, err := domainfolder.ParseOwner(Extension)
	require.NoError(tb, err)
	return parsed
}

func Upsert(
	tb testing.TB,
	repo *folder.Repository,
	id string,
) {
	tb.Helper()
	_, err := repo.Upsert(context.Background(), folder.Upsert{
		Space: Space,
		Owner: Owner(tb),
		Key:   id + "-key",
		ID:    id,
		Spec:  folder.Spec{Path: RepoPath, State: domainfolder.Ready()},
		Paths: Allowed{RepoPath: true},
	})
	require.NoError(tb, err)
}

func Seeded(
	tb testing.TB,
	roots folder.Roots,
) *folder.Repository {
	tb.Helper()
	ctx := context.Background()
	repo := Open(tb, roots)
	Upsert(tb, repo, "repo")
	_, err := repo.Create(ctx, Space, InsideRepo, "repo", "In", 0)
	require.NoError(tb, err)
	_, err = repo.Create(ctx, Space, Loose, NoParent, "Loose", 1)
	require.NoError(tb, err)
	require.NoError(tb, repo.Place(ctx, Space, "t1", domainfolder.Placement{Folder: InsideRepo}, Idle{}))
	require.NoError(tb, repo.Place(ctx, Space, "t2", domainfolder.Placement{Folder: InsideRepo, ParentThread: "t1"}, Idle{}))
	require.NoError(tb, repo.Place(ctx, Space, "t3", domainfolder.Placement{Folder: Loose}, Idle{}))
	return repo
}

type Idle struct{}

func (Idle) IsWorking(
	_ thread.ID,
) bool {
	return false
}

const SpaceRoot = "/work"

const SpaceName = "Work"

var ErrSpaceGone = errors.New("space is gone")

type Roots map[string]string

func (f Roots) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	root, found := f[id]
	if !found {
		return domainspace.Space{}, ErrSpaceGone
	}
	return domainspace.Space{ID: id, Name: SpaceName, Root: root}, nil
}
