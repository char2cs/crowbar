package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const worktreeKey = "wt:/spaces/s/git/feat.1"

func removeFixture(
	t *testing.T,
	state folder.State,
) ledger.Aggregate {
	t.Helper()
	owner := extensionOwner(t, "git")
	repo := ownedFolder(t, "repo", noParent, owner, repoKey)
	worktree := ownedFolder(t, worktreeID, "repo", owner, worktreeKey)
	worktree.Path = "/spaces/s/git/feat.1"
	worktree.State = state
	return seeded(t, repo, worktree)
}

func removeOf(
	t *testing.T,
	change func(*command.OwnerRemove),
) (
	cmd command.OwnerRemove,
) {
	t.Helper()
	cmd = command.OwnerRemove{
		Space:   testSpace,
		Owner:   extensionOwner(t, "git"),
		Key:     worktreeKey,
		Removal: command.OwnerRemoval{Origin: domain.UserOrigin()},
		Working: workingSet{},
	}
	change(&cmd)
	return cmd
}

func agentOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	origin, err := domain.NewOrigin(domain.OriginKindAgent, "claude")
	require.NoError(t, err)
	return origin
}

func TestOwnerRemove_Allowed(t *testing.T) {
	tests := []struct {
		name    string
		state   folder.State
		change  func(*command.OwnerRemove)
		deleted bool
	}{
		{"an empty ready folder whose path is gone, from any origin", folder.Ready(), func(c *command.OwnerRemove) {
			c.Removal = command.OwnerRemoval{Origin: agentOrigin(t)}
		}, true},
		{"a ready folder whose path exists, by the user", folder.Ready(), func(c *command.OwnerRemove) {
			c.Removal.PathExists = true
		}, true},
		{"a ready folder whose path exists, inside the prepare action", folder.Ready(), func(c *command.OwnerRemove) {
			c.Removal = command.OwnerRemoval{Origin: agentOrigin(t), PathExists: true, InsidePrepare: true}
		}, true},
		{"a failed folder, by the user", folder.Failed("boom"), func(*command.OwnerRemove) {}, true},
		{"a busy folder, inside the prepare action", folder.Busy("op-1"), func(c *command.OwnerRemove) {
			c.Removal = command.OwnerRemoval{Origin: agentOrigin(t), InsidePrepare: true}
		}, true},
		{"a key that does not exist is a no-op", folder.Ready(), func(c *command.OwnerRemove) {
			c.Key = "wt:/spaces/s/git/feat.2"
		}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := removeFixture(t, tc.state)
			cmd := removeOf(t, tc.change)

			require.NoError(t, cmd.Validate(&current))
			got := cmd.EmitEvent(&current)

			_, found := treeOf(t, got).Folder(worktreeID)
			assert.Equal(t, !tc.deleted, found)
		})
	}
}

func TestOwnerRemove_Refused(t *testing.T) {
	tests := []struct {
		name    string
		state   folder.State
		change  func(*command.OwnerRemove)
		want    problem.Code
		because error
	}{
		{"a path that exists from a background origin", folder.Ready(), func(c *command.OwnerRemove) {
			c.Removal = command.OwnerRemoval{Origin: agentOrigin(t), PathExists: true}
		}, problem.Forbidden, command.ErrRemovalRefused},
		{"a failed folder from a background origin", folder.Failed("boom"), func(c *command.OwnerRemove) {
			c.Removal = command.OwnerRemoval{Origin: agentOrigin(t)}
		}, problem.Forbidden, command.ErrRemovalRefused},
		{"a busy folder from a background origin", folder.Busy("op-1"), func(c *command.OwnerRemove) {
			c.Removal = command.OwnerRemoval{Origin: agentOrigin(t)}
		}, problem.Forbidden, command.ErrRemovalRefused},
		{"a folder under another call's lease, whatever the origin", folder.Busy("op-1"), func(c *command.OwnerRemove) {
			c.Removal.LeaseHeldByOther = true
		}, problem.OperationRunning, command.ErrLeaseHeld},
		{"a user folder owner", folder.Ready(), func(c *command.OwnerRemove) {
			c.Owner = folder.UserOwner()
		}, problem.Forbidden, command.ErrUserOwner},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := removeFixture(t, tc.state)
			cmd := removeOf(t, tc.change)

			err := cmd.Validate(&current)

			requireCode(t, tc.want, err)
			require.ErrorIs(t, err, tc.because)
			assert.Equal(t, current, cmd.EmitEvent(&current))
		})
	}
}

func TestOwnerRemove_APathThatExistsRemovesAndLiftsThePlacementRowsInside(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Ready()))
	cmd := removeOf(t, func(c *command.OwnerRemove) { c.Removal.PathExists = true })

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	_, found := treeOf(t, got).Folder(worktreeID)
	assert.False(t, found)
	placement, _ := treeOf(t, got).Placement("t1")
	assert.Equal(t, "repo", placement.Folder)
}

func TestOwnerRemove_AWorkingThreadRefusesTheRemoval(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Failed("boom")))
	cmd := removeOf(t, func(c *command.OwnerRemove) { c.Working = workingSet{"t1": true} })

	requireCode(t, problem.TreeSubtreeWorking, cmd.Validate(&current))
}

func TestOwnerRemove_AFolderWithChildrenWhosePathIsGoneStaysDetached(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Ready()))
	current.Ignore = map[string][]string{worktreeID: {"dist"}, "repo": {"out"}}
	cmd := removeOf(t, func(*command.OwnerRemove) {})

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	stored, found := treeOf(t, got).Folder(worktreeID)
	require.True(t, found)
	assert.True(t, stored.Detached)
	assert.Equal(t, map[string][]string{"repo": {"out"}}, got.Ignore)
	placement, _ := treeOf(t, got).Placement("t1")
	assert.Equal(t, worktreeID, placement.Folder)
}

func TestOwnerRemove_UserFoldersInsideMoveUpWithTheRemoval(t *testing.T) {
	tree, err := treeOf(t, removeFixture(t, folder.Ready())).InsertFolder(
		ownedFolder(t, "mine", worktreeID, folder.UserOwner(), ""), endOfLevel)
	require.NoError(t, err)
	current := ledger.NewAggregate(testSpace).WithTree(tree)
	cmd := removeOf(t, func(c *command.OwnerRemove) { c.Removal.PathExists = true })

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	moved, _ := treeOf(t, got).Folder("mine")
	assert.Equal(t, "repo", moved.Parent)
}

func TestOwnerRemove_RepeatingTheRemovalChangesNothing(t *testing.T) {
	current := removeFixture(t, folder.Ready())
	cmd := removeOf(t, func(*command.OwnerRemove) {})
	once := cmd.EmitEvent(&current)

	assert.Equal(t, once, cmd.EmitEvent(&once))
}

func TestOwnerRemove_ARemovalOnAnAggregateThatNeverExistedChangesNothing(t *testing.T) {
	got := removeOf(t, func(*command.OwnerRemove) {}).EmitEvent(nil)

	assert.Empty(t, got.Folders)
}
