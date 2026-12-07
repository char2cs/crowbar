package command_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"
	asynxstore "github.com/char2cs/asynx/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const (
	testSpace  = "space-1"
	otherSpace = "space-2"
	endOfLevel = 1 << 20
	userOwner  = "user"
	gitOwner   = "git"
	noParent   = ""
	shards     = 8
	queueDepth = 1000
)

type workingSet map[domain.ThreadID]bool

func (w workingSet) IsWorking(
	thread domain.ThreadID,
) bool {
	return w[thread]
}

type seeding struct {
	tree folder.Tree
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
	folder.Tree,
	error,
) {
	t.Helper()
	evt, err := ax.SendWait(context.Background(), cmd)
	if err != nil {
		return folder.Tree{}, err
	}
	tree, err := evt.Aggregate.Tree()
	require.NoError(t, err)
	return tree, nil
}

func seed(
	t *testing.T,
	ax asynx.Asynx[store.Aggregate],
	tree folder.Tree,
) {
	t.Helper()
	_, err := send(t, ax, seeding{tree: tree})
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
	tree folder.Tree,
	id string,
	parent string,
	ownerName string,
) folder.Tree {
	t.Helper()
	next, err := tree.InsertFolder(newFolder(t, tree.Space(), id, parent, ownerName), endOfLevel)
	require.NoError(t, err)
	return next
}

func withThread(
	t *testing.T,
	tree folder.Tree,
	id string,
	at folder.Placement,
) folder.Tree {
	t.Helper()
	next, err := tree.InsertThread(domain.ThreadID(id), at, endOfLevel)
	require.NoError(t, err)
	return next
}

func fixture(
	t *testing.T,
	space string,
) folder.Tree {
	t.Helper()
	tree := folder.Empty(space)
	tree = withFolder(t, tree, "u-a", noParent, userOwner)
	tree = withFolder(t, tree, "u-b", noParent, userOwner)
	tree = withFolder(t, tree, "repo", noParent, gitOwner)
	tree = withFolder(t, tree, "u-in", "repo", userOwner)
	tree = withFolder(t, tree, "u-deep", "u-a", userOwner)
	tree = withFolder(t, tree, "u-deep2", "u-a", userOwner)
	tree = withThread(t, tree, "t-a", folder.Placement{Folder: "u-a"})
	return tree
}

func seeded(
	t *testing.T,
) asynx.Asynx[store.Aggregate] {
	t.Helper()
	ax := newAsynx(t)
	seed(t, ax, fixture(t, testSpace))
	return ax
}

func orders(
	tree folder.Tree,
	parent string,
) (
	ids []string,
) {
	for _, row := range tree.Children(parent) {
		ids = append(ids, row.ID)
	}
	return ids
}

func gapFree(
	t *testing.T,
	tree folder.Tree,
) {
	t.Helper()
	parents := map[string]bool{"": true}
	for _, stored := range tree.Folders() {
		parents[stored.ID] = true
	}
	for _, placed := range tree.Placements() {
		parents[placed.Parent()] = true
	}
	for parent := range parents {
		for want, row := range tree.Children(parent) {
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

	tree, err := send(t, ax, command.CreateFolder(testSpace, "u-1", "", "One", 0))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-1"}, orders(tree, noParent))
}

func TestTreeEdit_KeepsOwnedFoldersAcrossEdits(t *testing.T) {
	ax := seeded(t)

	tree, err := send(t, ax, command.RenameFolder(testSpace, "u-a", "Renamed"))

	require.NoError(t, err)
	repo, found := tree.Folder("repo")
	require.True(t, found)
	assert.False(t, repo.Owner().IsUser())
	assert.Equal(t, "key:repo", repo.OwnerKey)
}

func TestTreeEdit_ConcurrentEditsInOneSpaceNeverInterleave(t *testing.T) {
	ax := newAsynx(t)
	tree := folder.Empty(testSpace)
	const folders = 24
	for i := range folders {
		tree = withFolder(t, tree, fmt.Sprintf("u-%02d", i), noParent, userOwner)
	}
	seed(t, ax, tree)

	var wg sync.WaitGroup
	for i := range folders {
		wg.Go(func() {
			id := fmt.Sprintf("u-%02d", i)
			_, err := send(t, ax, command.ReorderFolder(testSpace, id, (i*7)%folders, workingSet{}))
			assert.NoError(t, err)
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
			tree, err := send(t, ax, command.RenameFolder(space, "u-a", "In "+space))
			require.NoError(t, err)
			renamed, _ := tree.Folder("u-a")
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
	tree, err := send(t, ax, edit)
	if err == nil {
		gapFree(t, tree)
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
