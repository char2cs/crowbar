package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	testSpace  = "space-1"
	endOfLevel = 1 << 20
	noParent   = ""
	repoKey    = "repo:/src/crowbar"
	worktreeID = "wt-1"
)

type allowedPaths map[string]bool

func (a allowedPaths) Allows(
	path string,
) bool {
	return a[path]
}

type workingSet map[thread.ID]bool

func (w workingSet) IsWorking(
	thread thread.ID,
) bool {
	return w[thread]
}

func extensionOwner(
	t *testing.T,
	name string,
) folder.Owner {
	t.Helper()
	owner, err := folder.ParseOwner(name)
	require.NoError(t, err)
	return owner
}

func ownedFolder(
	t *testing.T,
	id string,
	parent string,
	owner folder.Owner,
	key string,
) folder.Folder {
	t.Helper()
	made, err := folder.New(id, testSpace, owner, key)
	require.NoError(t, err)
	made.Parent = parent
	made.Style.Label = id
	return made
}

func seeded(
	t *testing.T,
	folders ...folder.Folder,
) store.Aggregate {
	t.Helper()
	layout := tree.Empty(testSpace)
	for _, stored := range folders {
		var err error
		layout, err = layout.InsertFolder(stored, endOfLevel)
		require.NoError(t, err)
	}
	return store.NewAggregate(testSpace).WithTree(layout)
}

func withThreadIn(
	t *testing.T,
	aggregate store.Aggregate,
) store.Aggregate {
	t.Helper()
	layout, err := aggregate.Tree()
	require.NoError(t, err)
	layout, err = layout.InsertThread(thread.ID("t1"), folder.Placement{Folder: worktreeID}, endOfLevel)
	require.NoError(t, err)
	return aggregate.WithTree(layout)
}

func treeOf(
	t *testing.T,
	aggregate store.Aggregate,
) tree.Tree {
	t.Helper()
	layout, err := aggregate.Tree()
	require.NoError(t, err)
	return layout
}

func upsertOf(
	t *testing.T,
	change func(*command.OwnerUpsert),
) (
	cmd command.OwnerUpsert,
) {
	t.Helper()
	cmd = command.OwnerUpsert{
		Space: testSpace,
		Owner: extensionOwner(t, "git"),
		Key:   repoKey,
		ID:    worktreeID,
		Spec: command.OwnerSpec{
			Path:  "/src/crowbar",
			Style: style.Style{Label: "crowbar"},
			State: folder.Ready(),
		},
		Paths: allowedPaths{"/src/crowbar": true, "/src/other": true},
	}
	change(&cmd)
	return cmd
}

func requireUntouched(
	t *testing.T,
	cmd command.OwnerUpsert,
	current *store.Aggregate,
) {
	t.Helper()
	untouched := cmd.EmitEvent(current)
	if current == nil {
		assert.Empty(t, untouched.Folders)
		return
	}
	assert.Equal(t, *current, untouched)
}

func settle(
	t *testing.T,
	cmd command.OwnerUpsert,
	current *store.Aggregate,
) store.Aggregate {
	t.Helper()
	require.NoError(t, cmd.Validate(current))
	return cmd.EmitEvent(current)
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
	existing := seeded(t, ownedFolder(t, "first", noParent, extensionOwner(t, "git"), "repo:first"))

	got := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), &existing)

	stored, found := treeOf(t, got).Folder(worktreeID)
	require.True(t, found)
	assert.Equal(t, "git", stored.Owner().String())
	assert.Equal(t, repoKey, stored.OwnerKey)
	assert.Equal(t, "/src/crowbar", stored.Path)
	assert.Equal(t, uint64(1), stored.Rev)
	assert.Equal(t, 1, stored.Order)
}

func TestOwnerUpsert_CreatesInAnAggregateThatNeverExisted(t *testing.T) {
	got := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), nil)

	assert.Equal(t, testSpace, got.Space)
	assert.Len(t, got.Folders, 1)
}

func TestOwnerUpsert_RepeatingAWriteChangesNothing(t *testing.T) {
	first := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), nil)

	second := settle(t, upsertOf(t, func(c *command.OwnerUpsert) { c.ID = "wt-2" }), &first)

	assert.Equal(t, first, second)
}

func TestOwnerUpsert_ReplacesWhatTheOwnerWritesAndRaisesTheRev(t *testing.T) {
	first := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), nil)

	got := settle(t, upsertOf(t, func(c *command.OwnerUpsert) {
		c.Spec.Style.Label = "renamed"
		c.Spec.State = folder.Busy("op-1")
		c.ExpectedRev = 1
	}), &first)

	stored, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, "renamed", stored.Style.Label)
	assert.Equal(t, folder.Busy("op-1"), stored.State)
	assert.Equal(t, uint64(2), stored.Rev)
}

func TestOwnerUpsert_Refusals(t *testing.T) {
	held := withThreadIn(t, settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), nil))
	pinned := settle(t, upsertOf(t, func(c *command.OwnerUpsert) {
		c.Spec.ForThread = "t1"
	}), &held)
	tests := []upsertRefusal{
		{"the user owns no extension folder", nil, func(c *command.OwnerUpsert) {
			c.Owner = folder.UserOwner()
		}, problem.Forbidden, command.ErrUserOwner},
		{"a path outside the allowed roots", nil, func(c *command.OwnerUpsert) {
			c.Spec.Path = "/etc"
		}, problem.InvalidArgument, command.ErrPathOutside},
		{"a path with no allowed predicate", nil, func(c *command.OwnerUpsert) {
			c.Paths = nil
		}, problem.InvalidArgument, command.ErrPathOutside},
		{"a rev given for a folder that does not exist", nil, func(c *command.OwnerUpsert) {
			c.ExpectedRev = 1
		}, problem.InvalidArgument, command.ErrStale},
		{"a stale rev", &pinned, func(c *command.OwnerUpsert) {
			c.ExpectedRev = 9
		}, problem.InvalidArgument, command.ErrStale},
		{"a stale rev on an unchanged write", &pinned, func(c *command.OwnerUpsert) {
			c.Spec.ForThread = "t1"
			c.ExpectedRev = 9
		}, problem.InvalidArgument, command.ErrStale},
		{"a path change while the folder holds threads", &held, func(c *command.OwnerUpsert) {
			c.Spec.Path = "/src/other"
		}, problem.Conflict, nil},
		{"a second for-thread", &pinned, func(c *command.OwnerUpsert) {
			c.Spec.ForThread = "t2"
		}, problem.Conflict, nil},
		{"a busy state with no operation", nil, func(c *command.OwnerUpsert) {
			c.Spec.State = folder.State{Kind: folder.StateBusy}
		}, problem.InvalidArgument, command.ErrBusyWithoutOperation},
		{"an unknown state", nil, func(c *command.OwnerUpsert) {
			c.Spec.State = folder.State{Kind: "paused"}
		}, problem.InvalidArgument, command.ErrUnknownState},
		{"no id for a new folder", nil, func(c *command.OwnerUpsert) {
			c.ID = ""
		}, problem.InvalidArgument, nil},
		{"a parent that does not exist", nil, func(c *command.OwnerUpsert) {
			c.Spec.Parent = "nowhere"
		}, problem.NotFound, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type upsertRefusal struct {
	name    string
	current *store.Aggregate
	change  func(*command.OwnerUpsert)
	want    problem.Code
	because error
}

func (tc upsertRefusal) run(
	t *testing.T,
) {
	cmd := upsertOf(t, tc.change)

	err := cmd.Validate(tc.current)

	requireCode(t, tc.want, err)
	if tc.because != nil {
		require.ErrorIs(t, err, tc.because)
	}
	requireUntouched(t, cmd, tc.current)
}

func TestOwnerUpsert_AFolderWithNoPathMayReceiveItsFirstOneWhileHoldingThreads(t *testing.T) {
	bare := settle(t, upsertOf(t, func(c *command.OwnerUpsert) { c.Spec.Path = "" }), nil)
	held := withThreadIn(t, bare)

	got := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), &held)

	stored, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, "/src/crowbar", stored.Path)
}

func TestOwnerUpsert_ForThreadIsKeptWhenALaterWriteOmitsIt(t *testing.T) {
	first := settle(t, upsertOf(t, func(c *command.OwnerUpsert) { c.Spec.ForThread = "t1" }), nil)

	got := settle(t, upsertOf(t, func(c *command.OwnerUpsert) { c.Spec.Style.Label = "renamed" }), &first)

	stored, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, thread.ID("t1"), stored.ForThread())
}

func TestOwnerUpsert_TheSameKeyUnderAnotherOwnerIsAnotherFolder(t *testing.T) {
	first := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), nil)

	got := settle(t, upsertOf(t, func(c *command.OwnerUpsert) {
		c.Owner = extensionOwner(t, "flow")
		c.ID = "wt-2"
	}), &first)

	assert.Len(t, got.Folders, 2)
	original, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, "git", original.Owner().String())
}

func TestOwnerUpsert_ANewGenerationKeyNeverTouchesTheOlderFolder(t *testing.T) {
	first := settle(t, upsertOf(t, func(c *command.OwnerUpsert) { c.Key = "wt:/x.2" }), nil)

	got := settle(t, upsertOf(t, func(c *command.OwnerUpsert) {
		c.Key = "wt:/x.3"
		c.ID = "wt-3"
		c.Spec.Style.Label = "newer"
	}), &first)

	older, _ := treeOf(t, got).Folder(worktreeID)
	assert.Equal(t, "crowbar", older.Style.Label)
	assert.Equal(t, uint64(1), older.Rev)
}

func TestOwnerUpsert_AnUpsertOfTheSameKeyDrawsADetachedFolderAgain(t *testing.T) {
	first := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), nil)
	detached, err := treeOf(t, first).Detach(worktreeID)
	require.NoError(t, err)
	gone := first.WithTree(detached)

	got := settle(t, upsertOf(t, func(*command.OwnerUpsert) {}), &gone)

	stored, _ := treeOf(t, got).Folder(worktreeID)
	assert.False(t, stored.Detached)
}
