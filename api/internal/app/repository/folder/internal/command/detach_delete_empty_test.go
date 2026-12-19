package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDeleteEmptyOf_DeletesDetachedEmptyFoldersChildrenFirst(t *testing.T) {
	current := twoOwners(t)
	owner := extensionOwner(t, "git")
	detached := applied(t, command.DetachAll{Space: testSpace, Owner: owner}, &current)

	got := applied(t, command.DetachDeleteEmpty{Space: testSpace, Owner: owner, Working: workingSet{}}, &detached)

	ids := []string{}
	for _, stored := range treeOf(t, got).Folders() {
		ids = append(ids, stored.ID)
	}
	assert.ElementsMatch(t, []string{"theirs", "mine"}, ids)
}

func TestDeleteEmptyOf_KeepsAFolderThatHoldsAThreadAndItsAncestors(t *testing.T) {
	base := twoOwners(t)
	tree := treeOf(t, base)
	tree, err := tree.InsertThread(thread.ID("t1"), folder.Placement{Folder: "wt"}, endOfLevel)
	require.NoError(t, err)
	current := base.WithTree(tree)
	owner := extensionOwner(t, "git")
	detached := applied(t, command.DetachAll{Space: testSpace, Owner: owner}, &current)

	got := applied(t, command.DetachDeleteEmpty{Space: testSpace, Owner: owner, Working: workingSet{}}, &detached)

	assert.Len(t, treeOf(t, got).Folders(), 4)
}

func TestDeleteEmptyOf_NeverDeletesAFolderThatIsStillDrawn(t *testing.T) {
	current := twoOwners(t)

	got := applied(t, command.DetachDeleteEmpty{Space: testSpace, Owner: extensionOwner(t, "git"), Working: workingSet{}}, &current)

	assert.Equal(t, current, got)
}

func TestDeleteEmptyOf_TheUserOwnsNothingToDelete(t *testing.T) {
	current := twoOwners(t)

	refusedWith(t, command.DetachDeleteEmpty{Space: testSpace, Owner: folder.UserOwner(), Working: workingSet{}}, &current, problem.Forbidden)
}

func TestDeleteEmptyOf_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := command.DetachDeleteEmpty{Space: testSpace}

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.empty-deleted."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
