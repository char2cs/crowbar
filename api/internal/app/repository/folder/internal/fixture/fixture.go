package fixture

import (
	"context"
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
)

const (
	Space      = "space-1"
	Other      = "space-2"
	Home       = "/h"
	Extension  = "git"
	RepoPath   = "/src/crowbar"
	NoParent   = ""
	InsideRepo = "u-in"
	Loose      = "u-loose"
	RepoKey    = "repo-key"
)

func Open(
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
	repo, err := folder.New(ctx, db, events, snapshots, blobs, Home)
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

func Owner(
	t *testing.T,
) domainfolder.Owner {
	t.Helper()
	parsed, err := domainfolder.ParseOwner(Extension)
	require.NoError(t, err)
	return parsed
}

func Upsert(
	t *testing.T,
	repo *folder.Repository,
	id string,
) {
	t.Helper()
	_, err := repo.Upsert(context.Background(), folder.OwnerUpsert{
		Space: Space,
		Owner: Owner(t),
		Key:   id + "-key",
		ID:    id,
		Spec:  folder.OwnerSpec{Path: RepoPath, State: domainfolder.Ready()},
		Paths: Allowed{RepoPath: true},
	})
	require.NoError(t, err)
}

func Seeded(
	t *testing.T,
) *folder.Repository {
	t.Helper()
	ctx := context.Background()
	repo := Open(t)
	Upsert(t, repo, "repo")
	_, err := repo.Create(ctx, Space, InsideRepo, "repo", "In", 0)
	require.NoError(t, err)
	_, err = repo.Create(ctx, Space, Loose, NoParent, "Loose", 1)
	require.NoError(t, err)
	require.NoError(t, repo.Place(ctx, Space, "t1", domainfolder.Placement{Folder: InsideRepo}, Idle{}))
	require.NoError(t, repo.Place(ctx, Space, "t2", domainfolder.Placement{Folder: InsideRepo, ParentThread: "t1"}, Idle{}))
	require.NoError(t, repo.Place(ctx, Space, "t3", domainfolder.Placement{Folder: Loose}, Idle{}))
	return repo
}
