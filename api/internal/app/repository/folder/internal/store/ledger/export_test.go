package ledger_test

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const TestSpace = "space-1"

type Fixture struct {
	DB     *gorm.DB
	Store  store.Store
	Events models.Store
	Box    outbox.Outbox
}

func Open(
	t *testing.T,
) Fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "folder.db")
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	closer, ok := events.(io.Closer)
	require.True(t, ok)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
		require.NoError(t, closer.Close())
	})
	opened, err := store.New(context.Background(), db)
	require.NoError(t, err)
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	return Fixture{DB: db, Store: opened, Events: events, Box: box}
}

func (f Fixture) Project(
	t *testing.T,
	before ledger.Aggregate,
	after ledger.Aggregate,
	version int64,
) error {
	t.Helper()
	ctx := context.Background()
	return f.Events.Atomically(ctx, func(tx models.Tx) error {
		return store.Project(ctx, tx, models.Event[ledger.Aggregate]{
			AggregateID:       after.Space,
			Version:           version,
			Aggregate:         after,
			PreviousAggregate: before,
		})
	})
}

func (f Fixture) Facts(
	t *testing.T,
) (
	out []string,
) {
	t.Helper()
	entries, err := f.Box.ReadFrom(context.Background(), 0, 100)
	require.NoError(t, err)
	for _, entry := range entries {
		out = append(out, string(entry.Fact))
	}
	return out
}

func UserFolder(
	t *testing.T,
	id string,
) folder.Folder {
	t.Helper()
	created, err := folder.New(id, TestSpace, folder.UserOwner(), "")
	require.NoError(t, err)
	created.Style.Label = id
	return created
}

func AggregateOf(
	t *testing.T,
	folders ...folder.Folder,
) ledger.Aggregate {
	t.Helper()
	tree := domaintree.Empty(TestSpace)
	for _, created := range folders {
		var err error
		tree, err = tree.InsertFolder(created, 0)
		require.NoError(t, err)
	}
	return ledger.NewAggregate(TestSpace).WithTree(tree)
}
