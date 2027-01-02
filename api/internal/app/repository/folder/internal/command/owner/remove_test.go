package owner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func removeFixture(
	t *testing.T,
	state folder.State,
) ledger.Aggregate {
	t.Helper()
	owner := ExtensionOwner(t, "git")
	repo := OwnedFolder(t, "repo", NoParent, owner, RepoKey)
	worktree := OwnedFolder(t, WorktreeID, "repo", owner, WorktreeKey)
	worktree.Path = "/spaces/s/git/feat.1"
	worktree.State = state
	return Seeded(t, repo, worktree)
}

func agentOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	origin, err := event.NewOrigin(event.OriginKindAgent, "claude")
	require.NoError(t, err)
	return origin
}

func TestOwnerRemove_Allowed(t *testing.T) {
	tests := []struct {
		name    string
		state   folder.State
		change  func(*commandowner.Remove)
		deleted bool
	}{
		{"an empty ready folder whose path is gone, from any origin", folder.Ready(), func(c *commandowner.Remove) {
			c.Removal = commandowner.Removal{Origin: agentOrigin(t)}
		}, true},
		{"a ready folder whose path exists, by the user", folder.Ready(), func(c *commandowner.Remove) {
			c.Removal.PathExists = true
		}, true},
		{"a ready folder whose path exists, inside the prepare action", folder.Ready(), func(c *commandowner.Remove) {
			c.Removal = commandowner.Removal{Origin: agentOrigin(t), PathExists: true, InsidePrepare: true}
		}, true},
		{"a failed folder, by the user", folder.Failed("boom"), func(*commandowner.Remove) {}, true},
		{"a busy folder, inside the prepare action", folder.Busy("op-1"), func(c *commandowner.Remove) {
			c.Removal = commandowner.Removal{Origin: agentOrigin(t), InsidePrepare: true}
		}, true},
		{"a key that does not exist is a no-op", folder.Ready(), func(c *commandowner.Remove) {
			c.Key = "wt:/spaces/s/git/feat.2"
		}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := removeFixture(t, tc.state)
			cmd := RemoveOf(t, tc.change)

			require.NoError(t, cmd.Validate(&current))
			got := cmd.EmitEvent(&current)

			_, found := TreeOf(t, got).Folder(WorktreeID)
			assert.Equal(t, !tc.deleted, found)
		})
	}
}

func TestOwnerRemove_Refused(t *testing.T) {
	tests := []struct {
		name    string
		state   folder.State
		change  func(*commandowner.Remove)
		want    problem.Code
		because error
	}{
		{"a path that exists from a background origin", folder.Ready(), func(c *commandowner.Remove) {
			c.Removal = commandowner.Removal{Origin: agentOrigin(t), PathExists: true}
		}, problem.Forbidden, owned.ErrRemovalRefused},
		{"a failed folder from a background origin", folder.Failed("boom"), func(c *commandowner.Remove) {
			c.Removal = commandowner.Removal{Origin: agentOrigin(t)}
		}, problem.Forbidden, owned.ErrRemovalRefused},
		{"a busy folder from a background origin", folder.Busy("op-1"), func(c *commandowner.Remove) {
			c.Removal = commandowner.Removal{Origin: agentOrigin(t)}
		}, problem.Forbidden, owned.ErrRemovalRefused},
		{"a folder under another call's lease, whatever the origin", folder.Busy("op-1"), func(c *commandowner.Remove) {
			c.Removal.LeaseHeldByOther = true
		}, problem.OperationRunning, owned.ErrLeaseHeld},
		{"a user folder owner", folder.Ready(), func(c *commandowner.Remove) {
			c.Owner = folder.UserOwner()
		}, problem.Forbidden, owned.ErrUserOwner},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := removeFixture(t, tc.state)
			cmd := RemoveOf(t, tc.change)

			err := cmd.Validate(&current)

			requireCode(t, tc.want, err)
			require.ErrorIs(t, err, tc.because)
			assert.Equal(t, current, cmd.EmitEvent(&current))
		})
	}
}

func TestOwnerRemove_APathThatExistsRemovesAndLiftsThePlacementRowsInside(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Ready()))
	cmd := RemoveOf(t, func(c *commandowner.Remove) { c.Removal.PathExists = true })

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	_, found := TreeOf(t, got).Folder(WorktreeID)
	assert.False(t, found)
	placement, _ := TreeOf(t, got).Placement("t1")
	assert.Equal(t, "repo", placement.Folder)
}

func TestOwnerRemove_AWorkingThreadRefusesTheRemoval(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Failed("boom")))
	cmd := RemoveOf(t, func(c *commandowner.Remove) { c.Working = WorkingSet{"t1": true} })

	requireCode(t, problem.TreeSubtreeWorking, cmd.Validate(&current))
}

func TestOwnerRemove_AFolderWithChildrenWhosePathIsGoneStaysDetached(t *testing.T) {
	current := withThreadIn(t, removeFixture(t, folder.Ready()))
	current.Ignore = map[string][]string{WorktreeID: {"dist"}, "repo": {"out"}}
	cmd := RemoveOf(t, func(*commandowner.Remove) {})

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	stored, found := TreeOf(t, got).Folder(WorktreeID)
	require.True(t, found)
	assert.True(t, stored.Detached)
	assert.Equal(t, map[string][]string{"repo": {"out"}}, got.Ignore)
	placement, _ := TreeOf(t, got).Placement("t1")
	assert.Equal(t, WorktreeID, placement.Folder)
}

func TestOwnerRemove_UserFoldersInsideMoveUpWithTheRemoval(t *testing.T) {
	tree, err := TreeOf(t, removeFixture(t, folder.Ready())).InsertFolder(
		OwnedFolder(t, "mine", WorktreeID, folder.UserOwner(), ""), EndOfLevel,
	)
	require.NoError(t, err)
	current := ledger.NewAggregate(TestSpace).WithTree(tree)
	cmd := RemoveOf(t, func(c *commandowner.Remove) { c.Removal.PathExists = true })

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	moved, _ := TreeOf(t, got).Folder("mine")
	assert.Equal(t, "repo", moved.Parent)
}

func TestOwnerRemove_RepeatingTheRemovalChangesNothing(t *testing.T) {
	current := removeFixture(t, folder.Ready())
	cmd := RemoveOf(t, func(*commandowner.Remove) {})
	once := cmd.EmitEvent(&current)

	assert.Equal(t, once, cmd.EmitEvent(&once))
}

func TestOwnerRemove_ARemovalOnAnAggregateThatNeverExistedChangesNothing(t *testing.T) {
	got := RemoveOf(t, func(*commandowner.Remove) {}).EmitEvent(nil)

	assert.Empty(t, got.Folders)
}

func TestOwnerRemove_AGonePathThatHoldsItsOwnThreadStaysDetached(t *testing.T) {
	current := removeFixture(t, folder.Ready())
	tree := TreeOf(t, current)
	stored, _ := tree.Folder(WorktreeID)
	tree, err := tree.InsertThread("own", folder.Placement{Folder: WorktreeID}, 0)
	require.NoError(t, err)
	tree, err = tree.Update(WorktreeID, domaintree.Update{
		Rev: stored.Rev, Parent: stored.Parent, Path: stored.Path, Style: stored.Style, State: stored.State, ForThread: "own",
	})
	require.NoError(t, err)
	current = current.WithTree(tree)
	cmd := RemoveOf(t, func(*commandowner.Remove) {})

	require.NoError(t, cmd.Validate(&current))

	kept, found := TreeOf(t, cmd.EmitEvent(&current)).Folder(WorktreeID)
	assert.True(t, found)
	assert.True(t, kept.Detached)
}
