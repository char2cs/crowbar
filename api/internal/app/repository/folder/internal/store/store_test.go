package store_test

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const testSpace = "space-1"

type fixture struct {
	db     *gorm.DB
	store  store.Store
	events models.Store
	box    *outbox.Outbox
}

func open(
	t *testing.T,
) fixture {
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
	return fixture{db: db, store: opened, events: events, box: box}
}

func (f fixture) project(
	t *testing.T,
	before store.Aggregate,
	after store.Aggregate,
	version int64,
) error {
	t.Helper()
	ctx := context.Background()
	return f.events.Atomically(ctx, func(tx models.Tx) error {
		return store.Project(ctx, tx, models.Event[store.Aggregate]{
			AggregateID:       after.Space,
			Version:           version,
			Aggregate:         after,
			PreviousAggregate: before,
		})
	})
}

func (f fixture) facts(
	t *testing.T,
) (
	out []string,
) {
	t.Helper()
	entries, err := f.box.ReadFrom(context.Background(), 0, 100)
	require.NoError(t, err)
	for _, entry := range entries {
		out = append(out, string(entry.Fact))
	}
	return out
}

func userFolder(
	t *testing.T,
	id string,
) folder.Folder {
	t.Helper()
	created, err := folder.New(id, testSpace, folder.UserOwner(), "")
	require.NoError(t, err)
	created.Style.Label = id
	return created
}

func aggregateOf(
	t *testing.T,
	folders ...folder.Folder,
) store.Aggregate {
	t.Helper()
	tree := tree.Empty(testSpace)
	for _, created := range folders {
		var err error
		tree, err = tree.InsertFolder(created, 0)
		require.NoError(t, err)
	}
	return store.NewAggregate(testSpace).WithTree(tree)
}

func TestNew_IsRepeatable(t *testing.T) {
	f := open(t)

	_, err := store.New(context.Background(), f.db)

	assert.NoError(t, err)
}

func TestPurge_RemovesOnlyTheSpacesRows(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	kept := store.NewAggregate("other")
	require.NoError(t, f.project(t, store.NewAggregate(testSpace), withImage(t, "sha-1"), 1))
	require.NoError(t, f.project(t, kept, kept, 1))

	require.NoError(t, f.store.Purge(ctx, testSpace))

	snapshot, err := f.store.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
	assert.Zero(t, snapshot.Rev)
	refs, err := f.store.IconRefs(ctx)
	require.NoError(t, err)
	assert.Empty(t, refs)
	other, err := f.store.Get(ctx, "other")
	require.NoError(t, err)
	assert.EqualValues(t, 1, other.Rev)
}

func withImage(
	t *testing.T,
	ref string,
) store.Aggregate {
	t.Helper()
	pictured := userFolder(t, "pictured")
	pictured.Style.Icon = "image:" + ref
	return aggregateOf(t, pictured)
}
