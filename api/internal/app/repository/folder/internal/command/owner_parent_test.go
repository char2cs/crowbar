package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func placedUnderAUserFolder(
	t *testing.T,
) (
	aggregate ledger.Aggregate,
) {
	t.Helper()
	owner := extensionOwner(t, "git")
	aggregate = seeded(t,
		ownedFolder(t, "repo", noParent, owner, "repo:a"),
		ownedFolder(t, "mine", "repo", folder.UserOwner(), ""),
		ownedFolder(t, "other", noParent, owner, "repo:b"),
	)
	placed := ownedFolder(t, worktreeID, "mine", owner, repoKey)
	tree, err := treeOf(t, aggregate).InsertFolder(placed, endOfLevel)
	require.NoError(t, err)
	return aggregate.WithTree(tree)
}

func TestOwnerParent_AUserFolderBetweenTheFolderAndItsOwnedParentStays(t *testing.T) {
	current := placedUnderAUserFolder(t)

	got := settle(t, upsertOf(t, func(c *command.OwnerUpsert) {
		c.Spec.Parent = "repo"
		c.Spec.Style.Label = "renamed"
	}), &current)

	stored, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, "mine", stored.Parent)
}

func TestOwnerParent_AnotherOwnedParentMovesTheFolder(t *testing.T) {
	current := placedUnderAUserFolder(t)

	got := settle(t, upsertOf(t, func(c *command.OwnerUpsert) { c.Spec.Parent = "other" }), &current)

	stored, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, "other", stored.Parent)
}

func TestOwnerParent_AFolderUnderOnlyUserFoldersKeepsItsPlaceAtSpaceLevel(t *testing.T) {
	owner := extensionOwner(t, "git")
	aggregate := seeded(t, ownedFolder(t, "mine", noParent, folder.UserOwner(), ""))
	tree, err := treeOf(t, aggregate).InsertFolder(ownedFolder(t, worktreeID, "mine", owner, repoKey), endOfLevel)
	require.NoError(t, err)
	current := aggregate.WithTree(tree)

	got := settle(t, upsertOf(t, func(c *command.OwnerUpsert) {
		c.Spec.Parent = noParent
		c.Spec.Style.Label = "renamed"
	}), &current)

	stored, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, "mine", stored.Parent)
}
