package owner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/storage"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func withThreadIn(
	t *testing.T,
	aggregate ledger.Aggregate,
) ledger.Aggregate {
	t.Helper()
	tree, err := aggregate.Tree()
	require.NoError(t, err)
	tree, err = tree.InsertThread(domainthread.ID("t1"), folder.Placement{Folder: WorktreeID}, EndOfLevel)
	require.NoError(t, err)
	return aggregate.WithTree(tree)
}

func requireUntouched(
	t *testing.T,
	cmd commandowner.Upsert,
	current *ledger.Aggregate,
) {
	t.Helper()
	untouched := cmd.EmitEvent(current)
	if current == nil {
		assert.Empty(t, untouched.Folders)
		return
	}
	assert.Equal(t, *current, untouched)
}

func requireCode(
	t *testing.T,
	want problem.Code,
	err error,
) {
	t.Helper()
	require.Error(t, err)
	assert.Equal(t, want, problem.CodeOf(err))
}

func TestOwnerUpsert_CreatesTheFolderAtTheEndOfItsLevel(t *testing.T) {
	existing := Seeded(t, OwnedFolder(t, "first", NoParent, ExtensionOwner(t, "git"), "repo:first"))

	got := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), &existing)

	stored, found := TreeOf(t, got).Folder(WorktreeID)
	require.True(t, found)
	assert.Equal(t, "git", stored.Owner().String())
	assert.Equal(t, RepoKey, stored.OwnerKey)
	assert.Equal(t, "/src/crowbar", stored.Path)
	assert.Equal(t, uint64(1), stored.Rev)
	assert.Equal(t, 1, stored.Order)
}

func TestOwnerUpsert_CreatesInAnAggregateThatNeverExisted(t *testing.T) {
	got := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), nil)

	assert.Equal(t, TestSpace, got.Space)
	assert.Len(t, got.Folders, 1)
}

func TestOwnerUpsert_RepeatingAWriteChangesNothing(t *testing.T) {
	first := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), nil)

	second := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) { c.ID = "wt-2" }), &first)

	assert.Equal(t, first, second)
}

func TestOwnerUpsert_ReplacesWhatTheOwnerWritesAndRaisesTheRev(t *testing.T) {
	first := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), nil)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) {
		c.Spec.Style.Label = "renamed"
		c.Spec.State = folder.Busy("op-1")
		c.ExpectedRev = 1
	}), &first)

	stored, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, "renamed", stored.Style.Label)
	assert.Equal(t, folder.Busy("op-1"), stored.State)
	assert.Equal(t, uint64(2), stored.Rev)
}

func TestOwnerUpsert_Refusals(t *testing.T) {
	held := withThreadIn(t, Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), nil))
	pinned := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) {
		c.Spec.ForThread = "t1"
	}), &held)
	tests := []upsertRefusal{
		{"the user owns no extension folder", nil, func(c *commandowner.Upsert) {
			c.Owner = folder.UserOwner()
		}, problem.Forbidden, owned.ErrUserOwner},
		{"a path outside the allowed roots", nil, func(c *commandowner.Upsert) {
			c.Spec.Path = "/etc"
		}, problem.InvalidArgument, owned.ErrPathOutside},
		{"a path with no allowed predicate", nil, func(c *commandowner.Upsert) {
			c.Paths = nil
		}, problem.InvalidArgument, owned.ErrPathOutside},
		{"a rev given for a folder that does not exist", nil, func(c *commandowner.Upsert) {
			c.ExpectedRev = 1
		}, problem.Conflict, storage.Conflict{}},
		{"a stale rev", &pinned, func(c *commandowner.Upsert) {
			c.ExpectedRev = 9
		}, problem.Conflict, storage.Conflict{Revision: 2}},
		{"a stale rev on an unchanged write", &pinned, func(c *commandowner.Upsert) {
			c.Spec.ForThread = "t1"
			c.ExpectedRev = 9
		}, problem.Conflict, storage.Conflict{Revision: 2}},
		{"a path change while the folder holds threads", &held, func(c *commandowner.Upsert) {
			c.Spec.Path = "/src/other"
		}, problem.Conflict, nil},
		{"a second for-thread", &pinned, func(c *commandowner.Upsert) {
			c.Spec.ForThread = "t2"
		}, problem.Conflict, nil},
		{"a busy state with no operation", nil, func(c *commandowner.Upsert) {
			c.Spec.State = folder.State{Kind: folder.StateBusy}
		}, problem.InvalidArgument, owned.ErrBusyWithoutOperation},
		{"an unknown state", nil, func(c *commandowner.Upsert) {
			c.Spec.State = folder.State{Kind: "paused"}
		}, problem.InvalidArgument, owned.ErrUnknownState},
		{"no id for a new folder", nil, func(c *commandowner.Upsert) {
			c.ID = ""
		}, problem.InvalidArgument, nil},
		{"a parent that does not exist", nil, func(c *commandowner.Upsert) {
			c.Spec.Parent = "nowhere"
		}, problem.NotFound, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type upsertRefusal struct {
	name    string
	current *ledger.Aggregate
	change  func(*commandowner.Upsert)
	want    problem.Code
	because error
}

func (tc upsertRefusal) run(
	t *testing.T,
) {
	cmd := UpsertOf(t, tc.change)

	err := cmd.Validate(tc.current)

	requireCode(t, tc.want, err)
	if tc.because != nil {
		require.ErrorIs(t, err, tc.because)
	}
	requireUntouched(t, cmd, tc.current)
}

func TestOwnerUpsert_AFolderWithNoPathMayReceiveItsFirstOneWhileHoldingThreads(t *testing.T) {
	bare := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) { c.Spec.Path = "" }), nil)
	held := withThreadIn(t, bare)

	got := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), &held)

	stored, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, "/src/crowbar", stored.Path)
}

func TestOwnerUpsert_AWriteWithoutAPathKeepsThePathOfAFolderHoldingThreads(t *testing.T) {
	first := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), nil)
	held := withThreadIn(t, first)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) {
		c.Spec.Path = ""
		c.Spec.State = folder.Failed("gone")
	}), &held)

	stored, found := TreeOf(t, got).Folder(WorktreeID)
	require.True(t, found)
	assert.Equal(t, "/src/crowbar", stored.Path)
	assert.Equal(t, folder.Failed("gone"), stored.State)
}

func TestOwnerUpsert_ForThreadIsKeptWhenALaterWriteOmitsIt(t *testing.T) {
	first := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) { c.Spec.ForThread = "t1" }), nil)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) { c.Spec.Style.Label = "renamed" }), &first)

	stored, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, domainthread.ID("t1"), stored.ForThread())
}

func TestOwnerUpsert_TheSameKeyUnderAnotherOwnerIsAnotherFolder(t *testing.T) {
	first := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), nil)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) {
		c.Owner = ExtensionOwner(t, "flow")
		c.ID = "wt-2"
	}), &first)

	assert.Len(t, got.Folders, 2)
	original, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, "git", original.Owner().String())
}

func TestOwnerUpsert_ANewGenerationKeyNeverTouchesTheOlderFolder(t *testing.T) {
	first := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) { c.Key = "wt:/x.2" }), nil)

	got := Settle(t, UpsertOf(t, func(c *commandowner.Upsert) {
		c.Key = "wt:/x.3"
		c.ID = "wt-3"
		c.Spec.Style.Label = "newer"
	}), &first)

	older, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.Equal(t, "crowbar", older.Style.Label)
	assert.Equal(t, uint64(1), older.Rev)
}

func TestOwnerUpsert_AnUpsertOfTheSameKeyDrawsADetachedFolderAgain(t *testing.T) {
	first := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), nil)
	detached, err := TreeOf(t, first).Detach(WorktreeID)
	require.NoError(t, err)
	gone := first.WithTree(detached)

	got := Settle(t, UpsertOf(t, func(*commandowner.Upsert) {}), &gone)

	stored, _ := TreeOf(t, got).Folder(WorktreeID)
	assert.False(t, stored.Detached)
}

func TestRegression_AWorktreeWrittenForAThreadTakesItsPlace(t *testing.T) {
	git := ExtensionOwner(t, "git")
	current := Seeded(t, OwnedFolder(t, "repo", NoParent, git, "repo:first"), OwnedFolder(t, "last", "repo", git, "wt:last"))
	placed, err := TreeOf(t, current).InsertThread("talk", folder.Placement{Folder: "repo"}, 0)
	require.NoError(t, err)
	placed, err = placed.InsertThread("git", folder.Placement{Folder: "repo", ParentThread: "talk"}, 0)
	require.NoError(t, err)
	current = current.WithTree(placed)
	tests := []struct {
		name  string
		owns  domainthread.ID
		level string
		want  []string
	}{
		{"among the rows of the branch", "talk", "repo", []string{WorktreeID, "last"}},
		{"under its parent thread", "git", "talk", []string{WorktreeID}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Settle(t, upsertFor(t, "repo", tc.owns), &current)

			assert.Equal(t, tc.want, levelOf(t, got, tc.level))
		})
	}
}

func upsertFor(
	t *testing.T,
	parent string,
	owns domainthread.ID,
) commandowner.Upsert {
	t.Helper()
	return UpsertOf(t, func(c *commandowner.Upsert) {
		c.Spec.Parent, c.Spec.ForThread = parent, owns
	})
}

func levelOf(
	t *testing.T,
	aggregate ledger.Aggregate,
	parent string,
) (
	ids []string,
) {
	t.Helper()
	for _, listed := range TreeOf(t, aggregate).Children(parent) {
		ids = append(ids, listed.ID)
	}
	return ids
}
