package writer_test

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"sync"
	"testing"

	"github.com/char2cs/asynx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	commandwriter "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/writer"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	writerHome = "/h"
	crowd      = 24
)

type idleThreads struct{}

func (idleThreads) IsWorking(
	_ domainthread.ID,
) bool {
	return false
}

type writing struct {
	writer *commandwriter.Writer
	rows   store.Store
	blobs  *blob.Store
}

func openWriter(
	t *testing.T,
) writing {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "folder.db")
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	rows, err := store.New(ctx, db)
	require.NoError(t, err)
	blobs, err := blob.Open(filepath.Join(t.TempDir(), "blobs"))
	require.NoError(t, err)
	ax, err := asynx.New[ledger.Aggregate]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: spy.Shards, QueueDepth: spy.QueueDepth}).
		WithSyncProjection(`^folder\.`, store.Project).
		Build()
	require.NoError(t, err)
	writer := commandwriter.NewWriter(ax, rows, blobs, writerHome)
	t.Cleanup(func() {
		require.NoError(t, writer.Close(ctx))
		closeStores(t, db, events, snapshots)
	})
	return writing{writer: writer, rows: rows, blobs: blobs}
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

func (w writing) tree(
	t *testing.T,
	space string,
) domaintree.Tree {
	t.Helper()
	held, err := w.rows.Get(context.Background(), space)
	require.NoError(t, err)
	return held.Tree
}

func (w writing) upsertOwned(
	t *testing.T,
	space string,
	id string,
	key string,
) domaintree.Tree {
	t.Helper()
	tree, err := w.writer.Upsert(context.Background(), commandowner.OwnerUpsert{
		Space: space,
		Owner: spy.ExtensionOwner(t, spy.GitOwner),
		Key:   key,
		ID:    id,
		Spec:  commandowner.OwnerSpec{Style: style.Style{Label: id}, State: folder.Ready()},
	})
	require.NoError(t, err)
	return tree
}

func launch(
	group *sync.WaitGroup,
	results chan<- error,
	steps []func(i int) error,
	i int,
) {
	for _, step := range steps {
		group.Go(func() { results <- step(i) })
	}
}

func inParallel(
	steps []func(i int) error,
) (
	failures []error,
) {
	var group sync.WaitGroup
	results := make(chan error, crowd*len(steps))
	for i := range crowd {
		launch(&group, results, steps, i)
	}
	group.Wait()
	close(results)
	for err := range results {
		failures = append(failures, err)
	}
	return failures
}

func (w writing) everyCommand(
	t *testing.T,
) []func(i int) error {
	t.Helper()
	ctx := context.Background()
	owner := spy.ExtensionOwner(t, spy.GitOwner)
	return []func(i int) error{
		func(i int) error {
			_, err := w.writer.Create(ctx, spy.TestSpace, fmt.Sprintf("u-%d", i), spy.NoParent, "u", spy.EndOfLevel)
			return err
		},
		func(i int) error {
			spec := commandowner.OwnerSpec{State: folder.Ready()}
			_, err := w.writer.Upsert(ctx, commandowner.OwnerUpsert{
				Space: spy.TestSpace, Owner: owner, Key: fmt.Sprintf("k-%d", i), ID: fmt.Sprintf("o-%d", i), Spec: spec,
			})
			return err
		},
		func(i int) error {
			thread := domainthread.ID(fmt.Sprintf("t-%d", i))
			return w.writer.Place(ctx, spy.TestSpace, thread, folder.Placement{Folder: "home", Order: spy.EndOfLevel}, spy.WorkingSet{})
		},
		func(i int) error {
			_, err := w.writer.Allocate(ctx, spy.TestSpace, spy.Extension, "work", fmt.Sprintf("call-%d", i))
			return err
		},
		func(i int) error {
			return w.writer.RegisterAllocation(ctx, spy.TestSpace, spy.Extension, fmt.Sprintf("/imported/%d", i))
		},
		func(i int) error {
			_, err := w.writer.PutIcon(ctx, spy.TestSpace, owner, "own", []byte(fmt.Sprintf("icon-%d", i)))
			return err
		},
	}
}

func TestWriter_SerializesEveryCommandOfOneSpace(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, spy.TestSpace, "home", spy.NoParent, "home", spy.EndOfLevel)
	require.NoError(t, err)
	w.upsertOwned(t, spy.TestSpace, "own", "own-key")

	for _, err := range inParallel(w.everyCommand(t)) {
		require.NoError(t, err)
	}

	tree := w.tree(t, spy.TestSpace)
	assert.Len(t, tree.Placements(), crowd)
	assert.Len(t, tree.Folders(), 2+2*crowd)
	spy.GapFree(t, tree)
	held, err := w.rows.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	assert.Len(t, held.Allocations, 2*crowd)
}

func TestWriter_SpacesDoNotShareState(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	spaces := []string{spy.TestSpace, spy.OtherSpace}
	steps := []func(i int) error{
		func(i int) error {
			_, err := w.writer.Create(ctx, spy.TestSpace, fmt.Sprintf("%s-u-%d", spy.TestSpace, i), spy.NoParent, "u", spy.EndOfLevel)
			return err
		},
		func(i int) error {
			_, err := w.writer.Create(ctx, spy.OtherSpace, fmt.Sprintf("%s-u-%d", spy.OtherSpace, i), spy.NoParent, "u", spy.EndOfLevel)
			return err
		},
	}

	for _, err := range inParallel(steps) {
		require.NoError(t, err)
	}

	for _, space := range spaces {
		tree := w.tree(t, space)
		assert.Len(t, tree.Folders(), crowd)
		spy.GapFree(t, tree)
	}
}

func TestWriter_ForgetRemovesOnlyThatSpacesData(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	image := []byte("space icon")
	for _, space := range []string{spy.TestSpace, spy.OtherSpace} {
		w.upsertOwned(t, space, space+"-own", "key")
		require.NoError(t, w.writer.Place(ctx, space, domainthread.ID("t-"+space), folder.Placement{Folder: space + "-own"}, spy.WorkingSet{}))
	}
	_, err := w.writer.PutIcon(ctx, spy.TestSpace, spy.ExtensionOwner(t, spy.GitOwner), spy.TestSpace+"-own", image)
	require.NoError(t, err)

	require.NoError(t, w.writer.Forget(ctx, spy.TestSpace))

	assert.Empty(t, w.tree(t, spy.TestSpace).Folders())
	assert.Empty(t, w.tree(t, spy.TestSpace).Placements())
	assert.Len(t, w.tree(t, spy.OtherSpace).Folders(), 1)
	assert.Len(t, w.tree(t, spy.OtherSpace).Placements(), 1)
	_, err = w.blobs.Get(blob.RefPrefix + digestOf(image))
	assert.ErrorIs(t, err, blob.ErrNotFound)
}

func TestWriter_ForgetOfAnUnknownSpaceSucceeds(t *testing.T) {
	assert.NoError(t, openWriter(t).writer.Forget(context.Background(), "never-existed"))
}

func TestWriter_ASpaceCanBeWrittenAgainAfterForget(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, spy.TestSpace, "own", "key")
	require.NoError(t, w.writer.Forget(ctx, spy.TestSpace))

	tree := w.upsertOwned(t, spy.TestSpace, "again", "key")

	assert.Len(t, tree.Folders(), 1)
}
