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
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func withThreadIn(
	t *testing.T,
	aggregate ledger.Aggregate,
) ledger.Aggregate {
	t.Helper()
	tree, err := aggregate.Tree()
	require.NoError(t, err)
	tree, err = tree.InsertThread(domainthread.ID("t1"), folder.Placement{Folder: spy.WorktreeID}, spy.EndOfLevel)
	require.NoError(t, err)
	return aggregate.WithTree(tree)
}

func requireUntouched(
	t *testing.T,
	cmd commandowner.OwnerUpsert,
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
	existing := spy.Seeded(t, spy.OwnedFolder(t, "first", spy.NoParent, spy.ExtensionOwner(t, "git"), "repo:first"))

	got := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), &existing)

	stored, found := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	require.True(t, found)
	assert.Equal(t, "git", stored.Owner().String())
	assert.Equal(t, spy.RepoKey, stored.OwnerKey)
	assert.Equal(t, "/src/crowbar", stored.Path)
	assert.Equal(t, uint64(1), stored.Rev)
	assert.Equal(t, 1, stored.Order)
}

func TestOwnerUpsert_CreatesInAnAggregateThatNeverExisted(t *testing.T) {
	got := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), nil)

	assert.Equal(t, spy.TestSpace, got.Space)
	assert.Len(t, got.Folders, 1)
}

func TestOwnerUpsert_RepeatingAWriteChangesNothing(t *testing.T) {
	first := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), nil)

	second := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.ID = "wt-2" }), &first)

	assert.Equal(t, first, second)
}

func TestOwnerUpsert_ReplacesWhatTheOwnerWritesAndRaisesTheRev(t *testing.T) {
	first := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), nil)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) {
		c.Spec.Style.Label = "renamed"
		c.Spec.State = folder.Busy("op-1")
		c.ExpectedRev = 1
	}), &first)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, "renamed", stored.Style.Label)
	assert.Equal(t, folder.Busy("op-1"), stored.State)
	assert.Equal(t, uint64(2), stored.Rev)
}

func TestOwnerUpsert_Refusals(t *testing.T) {
	held := withThreadIn(t, spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), nil))
	pinned := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) {
		c.Spec.ForThread = "t1"
	}), &held)
	tests := []upsertRefusal{
		{"the user owns no extension folder", nil, func(c *commandowner.OwnerUpsert) {
			c.Owner = folder.UserOwner()
		}, problem.Forbidden, owned.ErrUserOwner},
		{"a path outside the allowed roots", nil, func(c *commandowner.OwnerUpsert) {
			c.Spec.Path = "/etc"
		}, problem.InvalidArgument, owned.ErrPathOutside},
		{"a path with no allowed predicate", nil, func(c *commandowner.OwnerUpsert) {
			c.Paths = nil
		}, problem.InvalidArgument, owned.ErrPathOutside},
		{"a rev given for a folder that does not exist", nil, func(c *commandowner.OwnerUpsert) {
			c.ExpectedRev = 1
		}, problem.InvalidArgument, owned.ErrStale},
		{"a stale rev", &pinned, func(c *commandowner.OwnerUpsert) {
			c.ExpectedRev = 9
		}, problem.InvalidArgument, owned.ErrStale},
		{"a stale rev on an unchanged write", &pinned, func(c *commandowner.OwnerUpsert) {
			c.Spec.ForThread = "t1"
			c.ExpectedRev = 9
		}, problem.InvalidArgument, owned.ErrStale},
		{"a path change while the folder holds threads", &held, func(c *commandowner.OwnerUpsert) {
			c.Spec.Path = "/src/other"
		}, problem.Conflict, nil},
		{"a second for-thread", &pinned, func(c *commandowner.OwnerUpsert) {
			c.Spec.ForThread = "t2"
		}, problem.Conflict, nil},
		{"a busy state with no operation", nil, func(c *commandowner.OwnerUpsert) {
			c.Spec.State = folder.State{Kind: folder.StateBusy}
		}, problem.InvalidArgument, owned.ErrBusyWithoutOperation},
		{"an unknown state", nil, func(c *commandowner.OwnerUpsert) {
			c.Spec.State = folder.State{Kind: "paused"}
		}, problem.InvalidArgument, owned.ErrUnknownState},
		{"no id for a new folder", nil, func(c *commandowner.OwnerUpsert) {
			c.ID = ""
		}, problem.InvalidArgument, nil},
		{"a parent that does not exist", nil, func(c *commandowner.OwnerUpsert) {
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
	change  func(*commandowner.OwnerUpsert)
	want    problem.Code
	because error
}

func (tc upsertRefusal) run(
	t *testing.T,
) {
	cmd := spy.UpsertOf(t, tc.change)

	err := cmd.Validate(tc.current)

	requireCode(t, tc.want, err)
	if tc.because != nil {
		require.ErrorIs(t, err, tc.because)
	}
	requireUntouched(t, cmd, tc.current)
}

func TestOwnerUpsert_AFolderWithNoPathMayReceiveItsFirstOneWhileHoldingThreads(t *testing.T) {
	bare := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Spec.Path = "" }), nil)
	held := withThreadIn(t, bare)

	got := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), &held)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, "/src/crowbar", stored.Path)
}

func TestOwnerUpsert_ForThreadIsKeptWhenALaterWriteOmitsIt(t *testing.T) {
	first := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Spec.ForThread = "t1" }), nil)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Spec.Style.Label = "renamed" }), &first)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, domainthread.ID("t1"), stored.ForThread())
}

func TestOwnerUpsert_TheSameKeyUnderAnotherOwnerIsAnotherFolder(t *testing.T) {
	first := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), nil)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) {
		c.Owner = spy.ExtensionOwner(t, "flow")
		c.ID = "wt-2"
	}), &first)

	assert.Len(t, got.Folders, 2)
	original, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, "git", original.Owner().String())
}

func TestOwnerUpsert_ANewGenerationKeyNeverTouchesTheOlderFolder(t *testing.T) {
	first := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Key = "wt:/x.2" }), nil)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) {
		c.Key = "wt:/x.3"
		c.ID = "wt-3"
		c.Spec.Style.Label = "newer"
	}), &first)

	older, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, "crowbar", older.Style.Label)
	assert.Equal(t, uint64(1), older.Rev)
}

func TestOwnerUpsert_AnUpsertOfTheSameKeyDrawsADetachedFolderAgain(t *testing.T) {
	first := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), nil)
	detached, err := spy.TreeOf(t, first).Detach(spy.WorktreeID)
	require.NoError(t, err)
	gone := first.WithTree(detached)

	got := spy.Settle(t, spy.UpsertOf(t, func(*commandowner.OwnerUpsert) {}), &gone)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.False(t, stored.Detached)
}
