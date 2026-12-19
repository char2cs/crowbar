package owned_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func placedUnderAUserFolder(
	t *testing.T,
) (
	aggregate ledger.Aggregate,
) {
	t.Helper()
	owner := spy.ExtensionOwner(t, "git")
	aggregate = spy.Seeded(t,
		spy.OwnedFolder(t, "repo", spy.NoParent, owner, "repo:a"),
		spy.OwnedFolder(t, "mine", "repo", folder.UserOwner(), ""),
		spy.OwnedFolder(t, "other", spy.NoParent, owner, "repo:b"),
	)
	placed := spy.OwnedFolder(t, spy.WorktreeID, "mine", owner, spy.RepoKey)
	tree, err := spy.TreeOf(t, aggregate).InsertFolder(placed, spy.EndOfLevel)
	require.NoError(t, err)
	return aggregate.WithTree(tree)
}

func TestOwnerParent_AUserFolderBetweenTheFolderAndItsOwnedParentStays(t *testing.T) {
	current := placedUnderAUserFolder(t)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) {
		c.Spec.Parent = "repo"
		c.Spec.Style.Label = "renamed"
	}), &current)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, "mine", stored.Parent)
}

func TestOwnerParent_AnotherOwnedParentMovesTheFolder(t *testing.T) {
	current := placedUnderAUserFolder(t)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Spec.Parent = "other" }), &current)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, "other", stored.Parent)
}

func TestOwnerParent_AFolderUnderOnlyUserFoldersKeepsItsPlaceAtSpaceLevel(t *testing.T) {
	owner := spy.ExtensionOwner(t, "git")
	aggregate := spy.Seeded(t, spy.OwnedFolder(t, "mine", spy.NoParent, folder.UserOwner(), ""))
	tree, err := spy.TreeOf(t, aggregate).InsertFolder(spy.OwnedFolder(t, spy.WorktreeID, "mine", owner, spy.RepoKey), spy.EndOfLevel)
	require.NoError(t, err)
	current := aggregate.WithTree(tree)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) {
		c.Spec.Parent = spy.NoParent
		c.Spec.Style.Label = "renamed"
	}), &current)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, "mine", stored.Parent)
}
