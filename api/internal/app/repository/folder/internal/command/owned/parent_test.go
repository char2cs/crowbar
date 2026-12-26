package owned_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	owner := ExtensionOwner(t, "git")
	aggregate = Seeded(t,
		OwnedFolder(t, "repo", NoParent, owner, "repo:a"),
		OwnedFolder(t, "mine", "repo", folder.UserOwner(), ""),
		OwnedFolder(t, "other", NoParent, owner, "repo:b"),
	)
	placed := OwnedFolder(t, WorktreeID, "mine", owner, RepoKey)
	tree, err := TreeOf(t, aggregate).InsertFolder(placed, EndOfLevel)
	require.NoError(t, err)
	return aggregate.WithTree(tree)
}

func TestOwnerParent_AUserFolderBetweenTheFolderAndItsOwnedParentStays(t *testing.T) {
	current := placedUnderAUserFolder(t)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) {
		c.Spec.Parent = "repo"
		c.Spec.Style.Label = "renamed"
	}), &current)

	stored, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, "mine", stored.Parent)
}

func TestOwnerParent_AnotherOwnedParentMovesTheFolder(t *testing.T) {
	current := placedUnderAUserFolder(t)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) { c.Spec.Parent = "other" }), &current)

	stored, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, "other", stored.Parent)
}

func TestOwnerParent_AFolderUnderOnlyUserFoldersKeepsItsPlaceAtSpaceLevel(t *testing.T) {
	owner := ExtensionOwner(t, "git")
	aggregate := Seeded(t, OwnedFolder(t, "mine", NoParent, folder.UserOwner(), ""))
	tree, err := TreeOf(t, aggregate).InsertFolder(OwnedFolder(t, WorktreeID, "mine", owner, RepoKey), EndOfLevel)
	require.NoError(t, err)
	current := aggregate.WithTree(tree)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) {
		c.Spec.Parent = NoParent
		c.Spec.Style.Label = "renamed"
	}), &current)

	stored, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, "mine", stored.Parent)
}
