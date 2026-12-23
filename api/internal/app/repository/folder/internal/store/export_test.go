package store_test

import (
	"context"
	"fmt"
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
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const TestSpace = "space-1"

type Fixture struct {
	DB     *gorm.DB
	Store  store.Store
	Events models.Store
	Box    outbox.Outbox
}

func Open(
	tb testing.TB,
) Fixture {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "folder.db")
	db, err := sqlite.OpenDB(path)
	require.NoError(tb, err)
	events, err := eventstore.NewEventStore(path)
	require.NoError(tb, err)
	closer, ok := events.(io.Closer)
	require.True(tb, ok)
	tb.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(tb, err)
		require.NoError(tb, sqlDB.Close())
		require.NoError(tb, closer.Close())
	})
	opened, err := store.New(context.Background(), db)
	require.NoError(tb, err)
	box, err := outbox.New(context.Background(), db)
	require.NoError(tb, err)
	return Fixture{DB: db, Store: opened, Events: events, Box: box}
}

func (f Fixture) Project(
	tb testing.TB,
	before ledger.Aggregate,
	after ledger.Aggregate,
	version int64,
) error {
	tb.Helper()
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
	tb testing.TB,
) (
	out []string,
) {
	tb.Helper()
	entries, err := f.Box.ReadFrom(context.Background(), 0, 100)
	require.NoError(tb, err)
	for _, entry := range entries {
		out = append(out, string(entry.Fact))
	}
	return out
}

func UserFolder(
	tb testing.TB,
	id string,
) folder.Folder {
	tb.Helper()
	created, err := folder.New(id, TestSpace, folder.UserOwner(), "")
	require.NoError(tb, err)
	created.Style.Label = id
	return created
}

func AggregateOf(
	tb testing.TB,
	folders ...folder.Folder,
) ledger.Aggregate {
	tb.Helper()
	tree := domaintree.Empty(TestSpace)
	for _, created := range folders {
		var err error
		tree, err = tree.InsertFolder(created, 0)
		require.NoError(tb, err)
	}
	return ledger.NewAggregate(TestSpace).WithTree(tree)
}

func CrowdedAggregate(
	tb testing.TB,
	rows int,
) ledger.Aggregate {
	tb.Helper()
	placed := map[thread.ID]folder.Placement{}
	for at := range rows {
		placed[thread.ID(fmt.Sprintf("thread-%04d", at))] = folder.Placement{Order: at}
	}
	return ledger.NewAggregate(TestSpace).WithTree(domaintree.Load(TestSpace, nil, placed))
}
