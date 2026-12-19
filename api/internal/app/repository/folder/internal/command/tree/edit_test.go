package tree_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestTreeEdit_RejectsAMissingSpace(t *testing.T) {
	ax := spy.NewAsynx(t)

	_, err := spy.Send(t, ax, commandtree.CreateFolder("", "u-1", "", "One", 0))

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}

func TestTreeEdit_StartsFromAnEmptySpace(t *testing.T) {
	ax := spy.NewAsynx(t)

	tree, err := spy.Send(t, ax, commandtree.CreateFolder(spy.TestSpace, "u-1", "", "One", 0))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-1"}, spy.Orders(tree, spy.NoParent))
}

func TestTreeEdit_KeepsOwnedFoldersAcrossEdits(t *testing.T) {
	ax := spy.SeededTree(t)

	tree, err := spy.Send(t, ax, commandtree.RenameFolder(spy.TestSpace, "u-a", "Renamed"))

	require.NoError(t, err)
	repo, found := tree.Folder("repo")
	require.True(t, found)
	assert.False(t, repo.Owner().IsUser())
	assert.Equal(t, "key:repo", repo.OwnerKey)
}

func TestTreeEdit_ConcurrentEditsInOneSpaceNeverInterleave(t *testing.T) {
	ax := spy.NewAsynx(t)
	tree := domaintree.Empty(spy.TestSpace)
	const folders = 24
	for i := range folders {
		tree = spy.WithFolder(t, tree, fmt.Sprintf("u-%02d", i), spy.NoParent, spy.UserOwner)
	}
	spy.Seed(t, ax, tree)

	var wg sync.WaitGroup
	for i := range folders {
		wg.Go(func() {
			id := fmt.Sprintf("u-%02d", i)
			_, err := spy.Send(t, ax, commandtree.ReorderFolder(spy.TestSpace, id, (i*7)%folders, spy.WorkingSet{}))
			if !errors.Is(err, commandtree.ErrUnchanged) {
				assert.NoError(t, err)
			}
		})
	}
	wg.Wait()

	final, err := spy.Send(t, ax, commandtree.RenameFolder(spy.TestSpace, "u-00", "Last"))
	require.NoError(t, err)
	assert.Len(t, final.Children(spy.NoParent), folders)
	spy.GapFree(t, final)
}

func TestTreeEdit_DifferentSpacesEditInParallel(t *testing.T) {
	ax := spy.NewAsynx(t)
	spaces := []string{spy.TestSpace, spy.OtherSpace}
	for _, space := range spaces {
		spy.Seed(t, ax, spy.Fixture(t, space))
	}

	var wg sync.WaitGroup
	for _, space := range spaces {
		wg.Go(func() {
			tree, err := spy.Send(t, ax, commandtree.RenameFolder(space, "u-a", "In "+space))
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
	tree, err := spy.Send(t, ax, edit)
	if err == nil {
		spy.GapFree(t, tree)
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
		ax := spy.NewAsynx(t)
		spy.Seed(t, ax, spy.Fixture(t, spy.TestSpace))
		edits := []asynxModels.Command[ledger.Aggregate]{
			commandtree.CreateFolder(spy.TestSpace, id, parent, label, index),
			commandtree.MoveFolder(spy.TestSpace, target, parent, at, spy.WorkingSet{}),
			commandtree.ReorderFolder(spy.TestSpace, target, index, spy.WorkingSet{}),
			commandtree.RenameFolder(spy.TestSpace, target, label),
			commandtree.DeleteFolder(spy.TestSpace, target, spy.WorkingSet{}),
		}
		for _, edit := range edits {
			applyAndCheck(t, ax, edit)
		}
	})
}
