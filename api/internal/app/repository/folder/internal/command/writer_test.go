package command_test

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/asynx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const (
	writerHome = "/h"
	crowd      = 24
)

type idleThreads struct{}

func (idleThreads) IsWorking(
	_ thread.ID,
) bool {
	return false
}

type writing struct {
	writer *command.Writer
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
	ax, err := asynx.New[store.Aggregate]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, QueueDepth: queueDepth}).
		WithSyncProjection(`^folder\.`, store.Project).
		Build()
	require.NoError(t, err)
	writer := command.NewWriter(ax, rows, blobs, writerHome)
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
) tree.Tree {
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
) tree.Tree {
	t.Helper()
	layout, err := w.writer.Upsert(context.Background(), command.OwnerUpsert{
		Space: space,
		Owner: extensionOwner(t, gitOwner),
		Key:   key,
		ID:    id,
		Spec:  command.OwnerSpec{Style: style.Style{Label: id}, State: folder.Ready()},
	})
	require.NoError(t, err)
	return layout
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
	owner := extensionOwner(t, gitOwner)
	return []func(i int) error{
		func(i int) error {
			_, err := w.writer.Create(ctx, testSpace, fmt.Sprintf("u-%d", i), noParent, "u", endOfLevel)
			return err
		},
		func(i int) error {
			spec := command.OwnerSpec{State: folder.Ready()}
			_, err := w.writer.Upsert(ctx, command.OwnerUpsert{
				Space: testSpace, Owner: owner, Key: fmt.Sprintf("k-%d", i), ID: fmt.Sprintf("o-%d", i), Spec: spec,
			})
			return err
		},
		func(i int) error {
			thread := thread.ID(fmt.Sprintf("t-%d", i))
			return w.writer.Place(ctx, testSpace, thread, folder.Placement{Folder: "home", Order: endOfLevel}, workingSet{})
		},
		func(i int) error {
			_, err := w.writer.Allocate(ctx, testSpace, extension, "work", fmt.Sprintf("call-%d", i))
			return err
		},
		func(i int) error {
			return w.writer.RegisterAllocation(ctx, testSpace, extension, fmt.Sprintf("/imported/%d", i))
		},
		func(i int) error {
			_, err := w.writer.PutIcon(ctx, testSpace, owner, "own", []byte(fmt.Sprintf("icon-%d", i)))
			return err
		},
	}
}

func TestWriter_SerializesEveryCommandOfOneSpace(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, testSpace, "home", noParent, "home", endOfLevel)
	require.NoError(t, err)
	w.upsertOwned(t, testSpace, "own", "own-key")

	for _, err := range inParallel(w.everyCommand(t)) {
		require.NoError(t, err)
	}

	layout := w.tree(t, testSpace)
	assert.Len(t, layout.Placements(), crowd)
	assert.Len(t, layout.Folders(), 2+2*crowd)
	gapFree(t, layout)
	held, err := w.rows.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Len(t, held.Allocations, 2*crowd)
}

func TestWriter_SpacesDoNotShareState(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	spaces := []string{testSpace, otherSpace}
	steps := []func(i int) error{
		func(i int) error {
			_, err := w.writer.Create(ctx, testSpace, fmt.Sprintf("%s-u-%d", testSpace, i), noParent, "u", endOfLevel)
			return err
		},
		func(i int) error {
			_, err := w.writer.Create(ctx, otherSpace, fmt.Sprintf("%s-u-%d", otherSpace, i), noParent, "u", endOfLevel)
			return err
		},
	}

	for _, err := range inParallel(steps) {
		require.NoError(t, err)
	}

	for _, space := range spaces {
		layout := w.tree(t, space)
		assert.Len(t, layout.Folders(), crowd)
		gapFree(t, layout)
	}
}
