package owner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainorigin "github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func removeFixture(
	t *testing.T,
	state folder.State,
) ledger.Aggregate {
	t.Helper()
	owner := spy.ExtensionOwner(t, "git")
	repo := spy.OwnedFolder(t, "repo", spy.NoParent, owner, spy.RepoKey)
	worktree := spy.OwnedFolder(t, spy.WorktreeID, "repo", owner, spy.WorktreeKey)
	worktree.Path = "/spaces/s/git/feat.1"
	worktree.State = state
	return spy.Seeded(t, repo, worktree)
}

func agentOrigin(
	t *testing.T,
) domainorigin.Origin {
	t.Helper()
	origin, err := domainorigin.New(domainorigin.KindAgent, "claude")
	require.NoError(t, err)
	return origin
}

func TestOwnerRemove_Allowed(t *testing.T) {
	tests := []struct {
		name    string
		state   folder.State
		change  func(*commandowner.OwnerRemove)
		deleted bool
	}{
		{"an empty ready folder whose path is gone, from any origin", folder.Ready(), func(c *commandowner.OwnerRemove) {
			c.Removal = commandowner.OwnerRemoval{Origin: agentOrigin(t)}
		}, true},
		{"a ready folder whose path exists, by the user", folder.Ready(), func(c *commandowner.OwnerRemove) {
			c.Removal.PathExists = true
		}, true},
		{"a ready folder whose path exists, inside the prepare action", folder.Ready(), func(c *commandowner.OwnerRemove) {
			c.Removal = commandowner.OwnerRemoval{Origin: agentOrigin(t), PathExists: true, InsidePrepare: true}
		}, true},
		{"a failed folder, by the user", folder.Failed("boom"), func(*commandowner.OwnerRemove) {}, true},
		{"a busy folder, inside the prepare action", folder.Busy("op-1"), func(c *commandowner.OwnerRemove) {
			c.Removal = commandowner.OwnerRemoval{Origin: agentOrigin(t), InsidePrepare: true}
		}, true},
		{"a key that does not exist is a no-op", folder.Ready(), func(c *commandowner.OwnerRemove) {
			c.Key = "wt:/spaces/s/git/feat.2"
		}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := removeFixture(t, tc.state)
			cmd := spy.RemoveOf(t, tc.change)

			require.NoError(t, cmd.Validate(&current))
			got := cmd.EmitEvent(&current)

			_, found := spy.TreeOf(t, got).Folder(spy.WorktreeID)
			assert.Equal(t, !tc.deleted, found)
		})
	}
}

func TestOwnerRemove_Refused(t *testing.T) {
	tests := []struct {
		name    string
		state   folder.State
		change  func(*commandowner.OwnerRemove)
		want    problem.Code
		because error
	}{
		{"a path that exists from a background origin", folder.Ready(), func(c *commandowner.OwnerRemove) {
			c.Removal = commandowner.OwnerRemoval{Origin: agentOrigin(t), PathExists: true}
		}, problem.Forbidden, owned.ErrRemovalRefused},
		{"a failed folder from a background origin", folder.Failed("boom"), func(c *commandowner.OwnerRemove) {
			c.Removal = commandowner.OwnerRemoval{Origin: agentOrigin(t)}
		}, problem.Forbidden, owned.ErrRemovalRefused},
		{"a busy folder from a background origin", folder.Busy("op-1"), func(c *commandowner.OwnerRemove) {
			c.Removal = commandowner.OwnerRemoval{Origin: agentOrigin(t)}
		}, problem.Forbidden, owned.ErrRemovalRefused},
		{"a folder under another call's lease, whatever the origin", folder.Busy("op-1"), func(c *commandowner.OwnerRemove) {
			c.Removal.LeaseHeldByOther = true
		}, problem.OperationRunning, owned.ErrLeaseHeld},
		{"a user folder owner", folder.Ready(), func(c *commandowner.OwnerRemove) {
			c.Owner = folder.UserOwner()
		}, problem.Forbidden, owned.ErrUserOwner},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := removeFixture(t, tc.state)
			cmd := spy.RemoveOf(t, tc.change)

			err := cmd.Validate(&current)

			requireCode(t, tc.want, err)
			require.ErrorIs(t, err, tc.because)
			assert.Equal(t, current, cmd.EmitEvent(&current))
		})
	}
}

func TestOwnerRemove_APathThatExistsRemovesAndLiftsThePlacementRowsInside(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Ready()))
	cmd := spy.RemoveOf(t, func(c *commandowner.OwnerRemove) { c.Removal.PathExists = true })

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	_, found := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.False(t, found)
	placement, _ := spy.TreeOf(t, got).Placement("t1")
	assert.Equal(t, "repo", placement.Folder)
}

func TestOwnerRemove_AWorkingThreadRefusesTheRemoval(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Failed("boom")))
	cmd := spy.RemoveOf(t, func(c *commandowner.OwnerRemove) { c.Working = spy.WorkingSet{"t1": true} })

	requireCode(t, problem.TreeSubtreeWorking, cmd.Validate(&current))
}

func TestOwnerRemove_AFolderWithChildrenWhosePathIsGoneStaysDetached(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Ready()))
	current.Ignore = map[string][]string{spy.WorktreeID: {"dist"}, "repo": {"out"}}
	cmd := spy.RemoveOf(t, func(*commandowner.OwnerRemove) {})

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	stored, found := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	require.True(t, found)
	assert.True(t, stored.Detached)
	assert.Equal(t, map[string][]string{"repo": {"out"}}, got.Ignore)
	placement, _ := spy.TreeOf(t, got).Placement("t1")
	assert.Equal(t, spy.WorktreeID, placement.Folder)
}

func TestOwnerRemove_UserFoldersInsideMoveUpWithTheRemoval(t *testing.T) {
	tree, err := spy.TreeOf(t, removeFixture(t, folder.Ready())).InsertFolder(
		spy.OwnedFolder(t, "mine", spy.WorktreeID, folder.UserOwner(), ""), spy.EndOfLevel)
	require.NoError(t, err)
	current := ledger.NewAggregate(spy.TestSpace).WithTree(tree)
	cmd := spy.RemoveOf(t, func(c *commandowner.OwnerRemove) { c.Removal.PathExists = true })

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	moved, _ := spy.TreeOf(t, got).Folder("mine")
	assert.Equal(t, "repo", moved.Parent)
}

func TestOwnerRemove_RepeatingTheRemovalChangesNothing(t *testing.T) {
	current := removeFixture(t, folder.Ready())
	cmd := spy.RemoveOf(t, func(*commandowner.OwnerRemove) {})
	once := cmd.EmitEvent(&current)

	assert.Equal(t, once, cmd.EmitEvent(&once))
}

func TestOwnerRemove_ARemovalOnAnAggregateThatNeverExistedChangesNothing(t *testing.T) {
	got := spy.RemoveOf(t, func(*commandowner.OwnerRemove) {}).EmitEvent(nil)

	assert.Empty(t, got.Folders)
}
