package tree_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestTreeEdit_RejectsAMissingSpace(t *testing.T) {
	ax := NewAsynx(t)

	_, err := Send(t, ax, commandtree.CreateFolder("", "u-1", "", "One", 0))

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}

func TestTreeEdit_StartsFromAnEmptySpace(t *testing.T) {
	ax := NewAsynx(t)

	tree, err := Send(t, ax, commandtree.CreateFolder(TestSpace, "u-1", "", "One", 0))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-1"}, Orders(tree, NoParent))
}

func TestTreeEdit_KeepsOwnedFoldersAcrossEdits(t *testing.T) {
	ax := SeededTree(t)

	tree, err := Send(t, ax, commandtree.RenameFolder(TestSpace, "u-a", "Renamed"))

	require.NoError(t, err)
	repo, found := tree.Folder("repo")
	require.True(t, found)
	assert.False(t, repo.Owner().IsUser())
	assert.Equal(t, "key:repo", repo.OwnerKey)
}

func TestTreeEdit_ConcurrentEditsInOneSpaceNeverInterleave(t *testing.T) {
	ax := NewAsynx(t)
	tree := domaintree.Empty(TestSpace)
	const folders = 24
	for i := range folders {
		tree = WithFolder(t, tree, fmt.Sprintf("u-%02d", i), NoParent, UserOwner)
	}
	Seed(t, ax, tree)

	var wg sync.WaitGroup
	for i := range folders {
		wg.Go(func() { reorderUnlessUnchanged(t, ax, i, folders) })
	}
	wg.Wait()

	final, err := Send(t, ax, commandtree.RenameFolder(TestSpace, "u-00", "Last"))
	require.NoError(t, err)
	assert.Len(t, final.Children(NoParent), folders)
	Ordered(t, final)
}

func TestTreeEdit_DifferentSpacesEditInParallel(t *testing.T) {
	ax := NewAsynx(t)
	spaces := []string{TestSpace, OtherSpace}
	for _, space := range spaces {
		Seed(t, ax, Fixture(t, space))
	}

	var wg sync.WaitGroup
	for _, space := range spaces {
		wg.Go(func() {
			tree, err := Send(t, ax, commandtree.RenameFolder(space, "u-a", "In "+space))
			require.NoError(t, err)
			renamed, _ := tree.Folder("u-a")
			assert.Equal(t, "In "+space, renamed.Style.Label)
		})
	}
	wg.Wait()
}

func applyAndCheck(
	t *testing.T,
	ax asynx.Asynx[ledger.Aggregate],
	edit asynxModels.Command[ledger.Aggregate],
) {
	t.Helper()
	tree, err := Send(t, ax, edit)
	if err == nil {
		Ordered(t, tree)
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
		ax := NewAsynx(t)
		Seed(t, ax, Fixture(t, TestSpace))
		edits := []asynxModels.Command[ledger.Aggregate]{
			commandtree.CreateFolder(TestSpace, id, parent, label, index),
			commandtree.MoveFolder(TestSpace, target, parent, at, WorkingSet{}),
			commandtree.MoveFolder(TestSpace, target, NoParent, index, WorkingSet{}),
			commandtree.RenameFolder(TestSpace, target, label),
			commandtree.DeleteFolder(TestSpace, target, WorkingSet{}),
		}
		for _, edit := range edits {
			applyAndCheck(t, ax, edit)
		}
	})
}

func reorderUnlessUnchanged(
	t *testing.T,
	ax asynx.Asynx[ledger.Aggregate],
	index int,
	folders int,
) {
	t.Helper()
	id := fmt.Sprintf("u-%02d", index)
	_, err := Send(t, ax, commandtree.MoveFolder(TestSpace, id, NoParent, (index*7)%folders, WorkingSet{}))
	if !errors.Is(err, commandtree.ErrUnchanged) {
		assert.NoError(t, err)
	}
}
