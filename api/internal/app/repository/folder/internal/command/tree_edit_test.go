package command_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"
	asynxstore "github.com/char2cs/asynx/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const (
	otherSpace = "space-2"
	userOwner  = "user"
	gitOwner   = "git"
	shards     = 8
	queueDepth = 1000
)

type seeding struct {
	tree tree.Tree
}

func (s seeding) AggregateID() string {
	return s.tree.Space()
}

func (s seeding) EventName() string {
	return "folder.seeded." + s.tree.Space()
}

func (s seeding) ShouldSnapshot() bool {
	return true
}

func (s seeding) Validate(
	_ *store.Aggregate,
) error {
	return nil
}

func (s seeding) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	base := store.NewAggregate(s.tree.Space())
	if current != nil {
		base = *current
	}
	return base.WithTree(s.tree)
}

func newAsynx(
	t *testing.T,
) asynx.Asynx[store.Aggregate] {
	t.Helper()
	ax, err := asynx.New[store.Aggregate]().
		WithEventStore(asynxstore.New()).
		WithSnapshotStore(asynxstore.NewSnapshots()).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, QueueDepth: queueDepth}).
		Build()
	require.NoError(t, err)
	t.Cleanup(func() { _ = ax.Shutdown(context.Background()) })
	return ax
}

func send(
	t *testing.T,
	ax asynx.Asynx[store.Aggregate],
	cmd asynxModels.Command[store.Aggregate],
) (
	tree.Tree,
	error,
) {
	t.Helper()
	evt, err := ax.SendWait(context.Background(), cmd)
	if err != nil {
		return tree.Tree{}, err
	}
	layout, err := evt.Aggregate.Tree()
	require.NoError(t, err)
	return layout, nil
}

func seed(
	t *testing.T,
	ax asynx.Asynx[store.Aggregate],
	layout tree.Tree,
) {
	t.Helper()
	_, err := send(t, ax, seeding{tree: layout})
	require.NoError(t, err)
}

func newFolder(
	t *testing.T,
	space string,
	id string,
	parent string,
	ownerName string,
) folder.Folder {
	t.Helper()
	owner, err := folder.ParseOwner(ownerName)
	require.NoError(t, err)
	key := ""
	if ownerName != userOwner {
		key = "key:" + id
	}
	created, err := folder.New(id, space, owner, key)
	require.NoError(t, err)
	created.Parent = parent
	created.Style.Label = id
	return created
}

func withFolder(
	t *testing.T,
	layout tree.Tree,
	id string,
	parent string,
	ownerName string,
) tree.Tree {
	t.Helper()
	next, err := layout.InsertFolder(newFolder(t, layout.Space(), id, parent, ownerName), endOfLevel)
	require.NoError(t, err)
	return next
}

func withThread(
	t *testing.T,
	layout tree.Tree,
	id string,
	at folder.Placement,
) tree.Tree {
	t.Helper()
	next, err := layout.InsertThread(thread.ID(id), at, endOfLevel)
	require.NoError(t, err)
	return next
}

func fixture(
	t *testing.T,
	space string,
) tree.Tree {
	t.Helper()
	layout := tree.Empty(space)
	layout = withFolder(t, layout, "u-a", noParent, userOwner)
	layout = withFolder(t, layout, "u-b", noParent, userOwner)
	layout = withFolder(t, layout, "repo", noParent, gitOwner)
	layout = withFolder(t, layout, "u-in", "repo", userOwner)
	layout = withFolder(t, layout, "u-deep", "u-a", userOwner)
	layout = withFolder(t, layout, "u-deep2", "u-a", userOwner)
	layout = withThread(t, layout, "t-a", folder.Placement{Folder: "u-a"})
	return layout
}

func seededTree(
	t *testing.T,
) asynx.Asynx[store.Aggregate] {
	t.Helper()
	ax := newAsynx(t)
	seed(t, ax, fixture(t, testSpace))
	return ax
}

func orders(
	layout tree.Tree,
	parent string,
) (
	ids []string,
) {
	for _, row := range layout.Children(parent) {
		ids = append(ids, row.ID)
	}
	return ids
}

func gapFree(
	t *testing.T,
	layout tree.Tree,
) {
	t.Helper()
	parents := map[string]bool{"": true}
	for _, stored := range layout.Folders() {
		parents[stored.ID] = true
	}
	for _, placed := range layout.Placements() {
		parents[placed.Parent()] = true
	}
	for parent := range parents {
		for want, row := range layout.Children(parent) {
			assert.Equal(t, want, row.Order, "level %q", parent)
		}
	}
}

func TestTreeEdit_RejectsAMissingSpace(t *testing.T) {
	ax := newAsynx(t)

	_, err := send(t, ax, command.CreateFolder("", "u-1", "", "One", 0))

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}

func TestTreeEdit_StartsFromAnEmptySpace(t *testing.T) {
	ax := newAsynx(t)

	layout, err := send(t, ax, command.CreateFolder(testSpace, "u-1", "", "One", 0))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-1"}, orders(layout, noParent))
}

func TestTreeEdit_KeepsOwnedFoldersAcrossEdits(t *testing.T) {
	ax := seededTree(t)

	layout, err := send(t, ax, command.RenameFolder(testSpace, "u-a", "Renamed"))

	require.NoError(t, err)
	repo, found := layout.Folder("repo")
	require.True(t, found)
	assert.False(t, repo.Owner().IsUser())
	assert.Equal(t, "key:repo", repo.OwnerKey)
}

func TestTreeEdit_ConcurrentEditsInOneSpaceNeverInterleave(t *testing.T) {
	ax := newAsynx(t)
	layout := tree.Empty(testSpace)
	const folders = 24
	for i := range folders {
		layout = withFolder(t, layout, fmt.Sprintf("u-%02d", i), noParent, userOwner)
	}
	seed(t, ax, layout)

	var wg sync.WaitGroup
	for i := range folders {
		wg.Go(func() {
			id := fmt.Sprintf("u-%02d", i)
			_, err := send(t, ax, command.ReorderFolder(testSpace, id, (i*7)%folders, workingSet{}))
			if !errors.Is(err, command.ErrUnchanged) {
				assert.NoError(t, err)
			}
		})
	}
	wg.Wait()

	final, err := send(t, ax, command.RenameFolder(testSpace, "u-00", "Last"))
	require.NoError(t, err)
	assert.Len(t, final.Children(noParent), folders)
	gapFree(t, final)
}

func TestTreeEdit_DifferentSpacesEditInParallel(t *testing.T) {
	ax := newAsynx(t)
	spaces := []string{testSpace, otherSpace}
	for _, space := range spaces {
		seed(t, ax, fixture(t, space))
	}

	var wg sync.WaitGroup
	for _, space := range spaces {
		wg.Go(func() {
			layout, err := send(t, ax, command.RenameFolder(space, "u-a", "In "+space))
			require.NoError(t, err)
			renamed, _ := layout.Folder("u-a")
			assert.Equal(t, "In "+space, renamed.Style.Label)
		})
	}
	wg.Wait()
}

func applyAndCheck(
	t *testing.T,
	ax asynx.Asynx[store.Aggregate],
	edit asynxModels.Command[store.Aggregate],
) {
	t.Helper()
	layout, err := send(t, ax, edit)
	if err == nil {
		gapFree(t, layout)
	}
}

func FuzzTreeEdits(f *testing.F) {
	f.Add("u-new", "u-a", "Label", 0, "u-b", 1)
	f.Add("", "repo", " ", -3, "u-in", 1<<20)
	f.Add("repo", "t-a", "\x00", 2, "u-a", 0)
	f.Fuzz(func(
		t *testing.T,
		id string,
		parent string,
		label string,
		index int,
		target string,
		at int,
	) {
		ax := newAsynx(t)
		seed(t, ax, fixture(t, testSpace))
		edits := []asynxModels.Command[store.Aggregate]{
			command.CreateFolder(testSpace, id, parent, label, index),
			command.MoveFolder(testSpace, target, parent, at, workingSet{}),
			command.ReorderFolder(testSpace, target, index, workingSet{}),
			command.RenameFolder(testSpace, target, label),
			command.DeleteFolder(testSpace, target, workingSet{}),
		}
		for _, edit := range edits {
			applyAndCheck(t, ax, edit)
		}
	})
}
