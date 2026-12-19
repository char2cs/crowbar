package detach_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestDeleteEmptyOf_DeletesDetachedEmptyFoldersChildrenFirst(t *testing.T) {
	current := twoOwners(t)
	owner := spy.ExtensionOwner(t, "git")
	detached := spy.Applied(t, detach.DetachAll{Space: spy.TestSpace, Owner: owner}, &current)

	got := spy.Applied(t, detach.DetachDeleteEmpty{Space: spy.TestSpace, Owner: owner, Working: spy.WorkingSet{}}, &detached)

	ids := []string{}
	for _, stored := range spy.TreeOf(t, got).Folders() {
		ids = append(ids, stored.ID)
	}
	assert.ElementsMatch(t, []string{"theirs", "mine"}, ids)
}

func TestDeleteEmptyOf_KeepsAFolderThatHoldsAThreadAndItsAncestors(t *testing.T) {
	base := twoOwners(t)
	tree := spy.TreeOf(t, base)
	tree, err := tree.InsertThread(thread.ID("t1"), folder.Placement{Folder: "wt"}, spy.EndOfLevel)
	require.NoError(t, err)
	current := base.WithTree(tree)
	owner := spy.ExtensionOwner(t, "git")
	detached := spy.Applied(t, detach.DetachAll{Space: spy.TestSpace, Owner: owner}, &current)

	got := spy.Applied(t, detach.DetachDeleteEmpty{Space: spy.TestSpace, Owner: owner, Working: spy.WorkingSet{}}, &detached)

	assert.Len(t, spy.TreeOf(t, got).Folders(), 4)
}

func TestDeleteEmptyOf_NeverDeletesAFolderThatIsStillDrawn(t *testing.T) {
	current := twoOwners(t)

	got := spy.Applied(t, detach.DetachDeleteEmpty{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), Working: spy.WorkingSet{}}, &current)

	assert.Equal(t, current, got)
}

func TestDeleteEmptyOf_TheUserOwnsNothingToDelete(t *testing.T) {
	current := twoOwners(t)

	spy.RefusedWith(t, detach.DetachDeleteEmpty{Space: spy.TestSpace, Owner: folder.UserOwner(), Working: spy.WorkingSet{}}, &current, problem.Forbidden)
}

func TestDeleteEmptyOf_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.DetachDeleteEmpty{Space: spy.TestSpace}

	assert.Equal(t, spy.TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.empty-deleted."+spy.TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
