package detach_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestDeleteEmptyOf_DeletesDetachedEmptyFoldersChildrenFirst(t *testing.T) {
	current := twoOwners(t)
	owner := ExtensionOwner(t, "git")
	detached := Applied(t, detach.All{Space: TestSpace, Owner: owner}, &current)

	got := Applied(t, detach.DeleteEmpty{Space: TestSpace, Owner: owner, Working: WorkingSet{}}, &detached)

	ids := []string{}
	for _, stored := range TreeOf(t, got).Folders() {
		ids = append(ids, stored.ID)
	}
	assert.ElementsMatch(t, []string{"theirs", "mine"}, ids)
}

func TestDeleteEmptyOf_KeepsAFolderThatHoldsAThreadAndItsAncestors(t *testing.T) {
	base := twoOwners(t)
	tree := TreeOf(t, base)
	tree, err := tree.InsertThread(thread.ID("t1"), folder.Placement{Folder: "wt"}, EndOfLevel)
	require.NoError(t, err)
	current := base.WithTree(tree)
	owner := ExtensionOwner(t, "git")
	detached := Applied(t, detach.All{Space: TestSpace, Owner: owner}, &current)

	got := Applied(t, detach.DeleteEmpty{Space: TestSpace, Owner: owner, Working: WorkingSet{}}, &detached)

	assert.Len(t, TreeOf(t, got).Folders(), 4)
}

func TestDeleteEmptyOf_NeverDeletesAFolderThatIsStillDrawn(t *testing.T) {
	current := twoOwners(t)

	got := Applied(t, detach.DeleteEmpty{Space: TestSpace, Owner: ExtensionOwner(t, "git"), Working: WorkingSet{}}, &current)

	assert.Equal(t, current, got)
}

func TestDeleteEmptyOf_TheUserOwnsNothingToDelete(t *testing.T) {
	current := twoOwners(t)

	RefusedWith(t, detach.DeleteEmpty{Space: TestSpace, Owner: folder.UserOwner(), Working: WorkingSet{}}, &current, problem.Forbidden)
}

func TestDeleteEmptyOf_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.DeleteEmpty{Space: TestSpace}

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.empty-deleted."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
