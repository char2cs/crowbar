package subtree_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/subtree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID = "space-1"
	owner   = extension.ID("flow")
	rowKey  = domainfolder.Key("run")
)

var errCrash = errors.New("crash")

type world struct {
	tree     tree.Tree
	working  map[string]bool
	wrote    map[string]bool
	deleted  []string
	steps    int
	crashAt  int
	crashed  bool
	failing  map[string]error
	sealed   map[string]bool
	anchored map[string]string
	onDelete func(id string)
	onEnded  func(id string)
}

func (w *world) step(
	name string,
) error {
	if err := w.failing[name]; err != nil {
		return err
	}
	w.steps++
	w.crashed = w.crashed || w.steps == w.crashAt
	if w.crashed {
		return errCrash
	}
	return nil
}

func (w *world) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: w.tree}, w.failing["tree"]
}

func (w *world) apply(
	name string,
	change func() (tree.Tree, error),
) (
	tree.Tree,
	error,
) {
	if err := w.step(name); err != nil {
		return tree.Tree{}, err
	}
	next, err := change()
	if err == nil {
		w.tree = next
	}
	return next, err
}

func (w *world) MarkRemoving(
	_ context.Context,
	_ string,
	id string,
) (
	tree.Tree,
	error,
) {
	return w.apply("mark", func() (
		tree.Tree,
		error,
	) {
		return w.tree.MarkRemoving(id)
	})
}

func (w *world) UnmarkRemoving(
	_ context.Context,
	_ string,
	id string,
) (
	tree.Tree,
	error,
) {
	return w.apply("unmark", func() (
		tree.Tree,
		error,
	) {
		return w.tree.UnmarkRemoving(id)
	})
}

func (w *world) Seal(
	_ context.Context,
	id string,
) (
	bool,
	error,
) {
	if err := w.failing["seal"]; err != nil {
		return false, err
	}
	w.sealed[id] = !w.wrote[id]
	return w.wrote[id], nil
}

func (w *world) Keep(
	_ context.Context,
	id string,
	dir string,
) error {
	if err := w.failing["keep"]; err != nil {
		return err
	}
	w.anchored[id] = dir
	return nil
}

func (w *world) Unseal(
	id string,
) {
	delete(w.sealed, id)
}

func (w *world) Lift(
	_ context.Context,
	_ string,
	id string,
	kept []thread.ID,
	was tree.Tree,
) (
	tree.Tree,
	error,
) {
	return w.apply("lift", func() (
		tree.Tree,
		error,
	) {
		return w.tree.Lift(id, kept, was)
	})
}

func (w *world) RemoveSubtree(
	_ context.Context,
	_ string,
	id string,
	doomed []thread.ID,
) (
	tree.Tree,
	error,
) {
	return w.apply("remove", func() (
		tree.Tree,
		error,
	) {
		return w.tree.RemoveSubtree(id, doomed)
	})
}

func (w *world) Working(
	_ context.Context,
	id string,
) (
	bool,
	error,
) {
	return w.working[id], w.failing["working"]
}

func (w *world) PersonWrote(
	_ context.Context,
	id string,
) (
	bool,
	error,
) {
	return w.wrote[id], w.failing["wrote"]
}

func (w *world) DeleteUnless(
	ctx context.Context,
	id string,
	keep func(context.Context, string) (bool, error),
) (
	bool,
	error,
) {
	if slices.Contains(w.deleted, id) {
		return false, problem.New(problem.NotFound, "thread: not found")
	}
	if w.onEnded != nil {
		w.onEnded(id)
	}
	if kept, err := keep(ctx, id); err != nil || kept {
		return kept, err
	}
	if err := w.step("delete"); err != nil {
		return false, err
	}
	w.deleted = append(w.deleted, id)
	if w.onDelete != nil {
		w.onDelete(id)
	}
	return false, nil
}

func (w *world) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: spaceID}}, w.failing["spaces"]
}

func insert(
	t *testing.T,
	current tree.Tree,
	id string,
	parent string,
	ownedBy domainfolder.Owner,
) tree.Tree {
	t.Helper()
	key := ""
	if !ownedBy.IsUser() {
		key = id
	}
	made, err := domainfolder.New(id, spaceID, ownedBy, key)
	require.NoError(t, err)
	made.Parent = parent
	made.Style.Label = id
	next, err := current.InsertFolder(made, len(current.Children(parent)))
	require.NoError(t, err)
	return next
}

func chat(
	t *testing.T,
	current tree.Tree,
	id thread.ID,
	at domainfolder.Placement,
) tree.Tree {
	t.Helper()
	next, err := current.InsertThread(id, at, len(current.Children(at.Parent())))
	require.NoError(t, err)
	return next
}

func withPath(
	current tree.Tree,
	id string,
	path string,
) tree.Tree {
	folders := current.Folders()
	for i := range folders {
		if folders[i].ID == id {
			folders[i].Path = path
		}
	}
	return tree.Load(current.Space(), folders, current.Placements())
}

func newWorld(
	t *testing.T,
) *world {
	t.Helper()
	current := insert(t, tree.Empty(spaceID), "run", "", domainfolder.ExtensionOwner(owner))
	current = withPath(current, "run", "/work/run")
	current = chat(t, current, "above", domainfolder.Placement{})
	current = chat(t, current, "agents", domainfolder.Placement{Folder: "run"})
	current = chat(t, current, "agents-helper", domainfolder.Placement{Folder: "run", ParentThread: "agents"})
	current = chat(t, current, "mine", domainfolder.Placement{Folder: "run"})
	current = chat(t, current, "my-helper", domainfolder.Placement{Folder: "run", ParentThread: "mine"})
	current = insert(t, current, "dragged", "run", domainfolder.UserOwner())
	current = chat(t, current, "also-mine", domainfolder.Placement{Folder: "dragged"})
	current = chat(t, current, "theirs", domainfolder.Placement{Folder: "dragged"})
	return &world{tree: current, wrote: map[string]bool{"mine": true, "also-mine": true}, failing: map[string]error{}, sealed: map[string]bool{}, anchored: map[string]string{}}
}

func (w *world) remover() subtree.Remover {
	return subtree.New(w, w, w, w, w, w)
}

func (w *world) requireRemoved(
	t *testing.T,
) {
	t.Helper()
	top := w.tree.Children("")
	var names []string
	for _, item := range top {
		names = append(names, item.ID)
	}
	assert.Equal(t, []string{"mine", "also-mine", "above"}, names)
	assert.Empty(t, w.tree.Folders())
	assert.ElementsMatch(t, []string{"agents", "agents-helper", "my-helper", "theirs"}, w.deleted)
	for _, item := range top {
		assert.Equal(t, row.Thread, item.Kind)
	}
}

func TestRemoveWithThreads_KeepsWhatAPersonWroteInAndRemovesTheRest(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey))

	w.requireRemoved(t)
}

func TestRemoveWithThreads_AnUnknownKeyIsNothingToDo(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, "nowhere"))
	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), "other", spaceID, rowKey))

	assert.Zero(t, w.steps)
}

func TestRemoveWithThreads_Refused(t *testing.T) {
	tests := []struct {
		name    string
		working string
	}{
		{"while a chat in it works", "agents"},
		{"while a chat further down works", "theirs"},
		{"while one of mine works", "mine"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.working = map[string]bool{tc.working: true}

			err := w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey)

			assert.Equal(t, problem.TreeSubtreeWorking, problem.CodeOf(err))
			require.ErrorContains(t, err, "A chat in here is still working; stop it first")
			assert.Zero(t, w.steps)
		})
	}
}

func TestRemoveWithThreads_DeletesAChatOnlyAfterTheOnesUnderIt(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey))

	assert.Less(t, slices.Index(w.deleted, "agents-helper"), slices.Index(w.deleted, "agents"))
}

func TestRemoveWithThreads_AChatAPersonWritesInWhileAnotherGoesMovesUpToo(t *testing.T) {
	w := newWorld(t)
	w.onDelete = func(string) { w.wrote["agents"] = true }

	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey))

	placed, stays := w.tree.Placement("agents")
	require.True(t, stays)
	assert.Empty(t, placed.Parent())
	assert.NotContains(t, w.deleted, "agents")
	assert.Empty(t, w.tree.Folders())
	assert.Equal(t, []string{"agents", "mine", "also-mine", "above"}, topOf(w))
}

func TestRemoveWithThreads_AMessageTypedWhileTheRunnerEndsKeepsTheChat(t *testing.T) {
	w := newWorld(t)
	w.onEnded = func(id string) {
		if id == "theirs" {
			w.wrote["theirs"] = true
		}
	}

	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey))

	placed, stays := w.tree.Placement("theirs")
	require.True(t, stays)
	assert.Empty(t, placed.Parent())
	assert.NotContains(t, w.deleted, "theirs")
	assert.Equal(t, "/work/run", w.anchored["theirs"])
	assert.NotContains(t, w.sealed, "theirs")
	assert.Empty(t, w.tree.Folders())
	assert.Equal(t, []string{"mine", "also-mine", "theirs", "above"}, topOf(w))
}

func TestRemoveWithThreads_AChatThatWorksAgainEndsItWithNothingMarked(t *testing.T) {
	w := newWorld(t)
	w.working = map[string]bool{}
	w.onDelete = func(string) { w.working["agents"] = true }

	err := w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey)

	require.ErrorContains(t, err, "A chat in here is still working; stop it first")
	assert.Equal(t, problem.TreeSubtreeWorking, problem.CodeOf(err))
	requireUsable(t, w)
	assert.NotContains(t, w.deleted, "agents")
}

func TestRemoveWithThreads_AnyFailureEndsItWithNothingMarked(t *testing.T) {
	for _, step := range []string{"wrote", "keep", "lift", "seal", "delete", "remove"} {
		t.Run(step, func(t *testing.T) {
			w := newWorld(t)
			w.failing[step] = errCrash

			err := w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey)

			require.ErrorIs(t, err, errCrash)
			requireUsable(t, w)
		})
	}
}

func requireUsable(
	t *testing.T,
	w *world,
) {
	t.Helper()
	for _, stored := range w.tree.Folders() {
		assert.False(t, stored.Removing, stored.ID)
	}
	left := w.tree.ThreadsUnder("run")
	assert.NotEmpty(t, left)
	for _, id := range left {
		gone := slices.Contains(w.deleted, id.String())
		assert.True(t, gone || !w.sealed[id.String()], id)
	}
}

func TestRemoveWithThreads_FailuresSurface(t *testing.T) {
	for _, step := range []string{"tree", "working", "mark", "unmark"} {
		t.Run(step, func(t *testing.T) {
			w := newWorld(t)
			w.failing[step] = errCrash
			w.failing["lift"] = errCrash

			err := w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey)

			assert.ErrorIs(t, err, errCrash)
		})
	}
}

func TestRemoveWithThreads_AKeptChatKeepsTheDirectoryOfItsRow(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey))

	assert.Equal(t, map[string]string{"mine": "/work/run", "also-mine": "/work/run"}, w.anchored)
}

func TestRemoveWithThreads_AChatWrittenInLateKeepsItsDirectoryToo(t *testing.T) {
	w := newWorld(t)
	w.onDelete = func(string) { w.wrote["agents"] = true }

	require.NoError(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey))

	assert.Equal(t, "/work/run", w.anchored["agents"])
}

func TestResume_FinishesARemovalCutOffAtAnyStep(t *testing.T) {
	tests := []struct {
		name    string
		crashAt int
	}{
		{"after the mark", 2},
		{"after the chats were lifted", 3},
		{"between two deletions", 4},
		{"before the last deletion", 6},
		{"before the rows went", 7},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := cutOff(t, tc.crashAt)

			require.NoError(t, w.remover().Resume(t.Context()))

			w.requireRemoved(t)
		})
	}
}

func cutOff(
	t *testing.T,
	crashAt int,
) *world {
	t.Helper()
	w := newWorld(t)
	w.crashAt = crashAt
	require.ErrorIs(t, w.remover().RemoveWithThreads(t.Context(), owner, spaceID, rowKey), errCrash)
	w.crashAt, w.crashed = 0, false
	return w
}

func TestResume_LeavesRowsNobodyIsRemoving(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.remover().Resume(t.Context()))

	assert.Zero(t, w.steps)
}

func TestResume_AChatWrittenInSinceTheCrashStays(t *testing.T) {
	w := cutOff(t, 3)
	w.wrote["agents"] = true

	require.NoError(t, w.remover().Resume(t.Context()))

	_, stays := w.tree.Placement("agents")
	assert.True(t, stays)
	assert.NotContains(t, w.deleted, "agents")
}

func TestResume_AFailingRemovalDoesNotStopTheStartAndLeavesTheRowsUsable(t *testing.T) {
	w := cutOff(t, 2)
	w.failing["delete"] = errCrash

	require.NoError(t, w.remover().Resume(t.Context()))

	requireUsable(t, w)
}

func TestResume_AFailingSpaceListSurfaces(t *testing.T) {
	w := newWorld(t)
	w.failing["spaces"] = errCrash

	assert.ErrorIs(t, w.remover().Resume(t.Context()), errCrash)
}

func topOf(
	w *world,
) (
	names []string,
) {
	for _, item := range w.tree.Children("") {
		names = append(names, item.ID)
	}
	return names
}
