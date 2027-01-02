package relocation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func TestMoveFolder_RunEffectCallsOnlyTheThenAction(t *testing.T) {
	tests := []struct {
		name       string
		parent     string
		index      int
		wantValues map[string]any
		wantTrace  []string
	}{
		{
			"drop into a folder of the same owner",
			"wt2",
			3,
			map[string]any{"to-folder-id": "wt2", "to-owned-key": "wt:/w2", "index": float64(3)},
			[]string{"move:wt>wt2"},
		},
		{
			"drop into a user folder carries the nearest owned key",
			"inwt2",
			1,
			map[string]any{"to-folder-id": "inwt2", "to-owned-key": "wt:/w2", "index": float64(1)},
			[]string{"move:wt>inwt2"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: tc.parent, Index: tc.index})

			require.NoError(t, err)
			require.Len(t, w.extensions.calls, 1)
			call := w.extensions.calls[0]
			assert.Equal(t, gitOwner, call.owner)
			assert.Equal(t, reparentRule, call.action)
			assert.Equal(t, event.UserOrigin(), call.origin)
			assert.Equal(t, spaceID, call.call.SpaceID)
			assert.Equal(t, spaceRoot, call.call.SpaceRoot, "the owner may only run git inside the Space")
			assert.Equal(t, "wt", call.call.FolderID)
			assert.Equal(t, shape.FolderKey("wt:/w"), call.call.FolderKey)
			assert.Equal(t, tc.wantValues, mustJSON(t, call.values))
			assert.Equal(t, tc.wantTrace, w.repo.trace)
		})
	}
}

func TestMoveFolder_OrderIsWrittenOnlyAfterTheActionReturnsOk(t *testing.T) {
	tests := []struct {
		name      string
		actionErr error
		wantTrace []string
	}{
		{"action ok", nil, []string{"move:wt>wt2"}},
		{"action refuses", errors.New("rebase conflict"), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.actionErr = tc.actionErr
			w.extensions.onAction = w.traceAction

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: "wt2"})

			assert.Equal(t, tc.wantTrace == nil, err != nil)
			assert.Equal(t, append([]string{"action"}, tc.wantTrace...), w.repo.trace)
		})
	}
}

func TestMoveFolder_RefusalNamesTheExtension(t *testing.T) {
	tests := []struct {
		name      string
		rules     []shape.ConstraintRule
		actionErr error
		wantText  string
		wantCalls int
	}{
		{
			"deny effect",
			[]shape.ConstraintRule{{On: "move", Effect: "deny", Reason: lockReason}},
			nil,
			"git: " + lockReason,
			0,
		},
		{"then action fails", reparentOnMove(), errors.New("A row stays in the project home"), "git: ", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.rules["wt"] = tc.rules
			w.extensions.actionErr = tc.actionErr

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: "wt2"})

			var refused refusal.MoveRefused
			require.ErrorAs(t, err, &refused)
			require.ErrorIs(t, err, refusal.ErrMoveRefused)
			assert.Equal(t, gitOwner, refused.Extension)
			assert.Contains(t, refused.Error(), tc.wantText)
			assert.Equal(t, problem.Forbidden, problem.CodeOf(err))
			assert.Empty(t, w.repo.trace)
			assert.Len(t, w.extensions.calls, tc.wantCalls)
		})
	}
}

func TestMoveFolder_NoMoveRuleMovesInCore(t *testing.T) {
	tests := []struct {
		name  string
		rules []shape.ConstraintRule
	}{
		{"no rules", nil},
		{"only a file-write deny", []shape.ConstraintRule{{On: "file-write", Effect: "deny", Reason: lockReason}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.rules["wt"] = tc.rules

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: "ufolder"})

			require.NoError(t, err)
			assert.Equal(t, []string{"move:wt>ufolder"}, w.repo.trace)
			assert.Empty(t, w.extensions.calls)
		})
	}
}

func TestMoveFolder_DenyWinsOverRunWhateverTheOrder(t *testing.T) {
	deny := shape.ConstraintRule{On: "move", Effect: "deny", Reason: lockReason}
	run := shape.ConstraintRule{On: "move", Effect: "run", Then: reparentRule}
	for _, rules := range [][]shape.ConstraintRule{{run, deny}, {deny, run}} {
		w := dragWorld()
		w.extensions.rules["wt"] = rules

		_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: "wt2"})

		require.ErrorIs(t, err, refusal.ErrMoveRefused)
		assert.Empty(t, w.extensions.calls)
	}
}

func TestRegression_ADragThatKeepsItsBranchRunsNoThenAction(t *testing.T) {
	w := dragWorld()
	w.extensions.rules["repo"] = reparentOnMove()

	_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "repo", Parent: "outside"})

	require.NoError(t, err)
	assert.Empty(t, w.extensions.calls)
	assert.Equal(t, []string{"move:repo>outside"}, w.repo.trace)
}

func TestRegression_AWorktreeDroppedOnAThread(t *testing.T) {
	tests := []struct {
		name       string
		parent     string
		wantAbove  thread.ID
		wantParent string
		wantTarget []string
	}{
		{"of its own branch runs nothing", "talk", "talk", "repo", nil},
		{"with a worktree of its own replays onto that branch", "own", "own", "wt2", []string{"wt2"}},
		{"and the folder of that worktree does the same", "wt2", "", "wt2", []string{"wt2"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := rowsWorld()

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: tc.parent})

			require.NoError(t, err)
			moved, _ := w.repo.tree.Folder("wt")
			assert.Equal(t, tc.wantParent, moved.Parent)
			assert.Equal(t, tc.wantAbove, w.repo.tree.ParentThread("wt"))
			assert.Equal(t, tc.wantTarget, w.targets(t))
		})
	}
}

func TestRegression_ADenyRuleHoldsARowDroppedOnAThread(t *testing.T) {
	w := rowsWorld()
	w.extensions.rules["wt"] = []shape.ConstraintRule{{On: "move", Effect: "deny", Reason: lockReason}}

	_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: "talk"})

	require.ErrorIs(t, err, refusal.ErrMoveRefused)
	assert.Empty(t, w.repo.trace)
}

func TestRegression_AMoveCutShortAfterTheReplayIsFinishedByTheNextDrag(t *testing.T) {
	w := rowsWorld()
	w.repo.moveErr = errBoom
	drag := request.MoveFolder{Space: spaceID, ID: "wt", Parent: "own"}

	_, err := w.mover().MoveFolder(context.Background(), drag)

	require.ErrorIs(t, err, errBoom)
	assert.True(t, w.repo.tree.StaysUnder("wt", "own"))
	w.repo.moveErr = nil
	_, err = w.mover().MoveFolder(context.Background(), drag)
	require.NoError(t, err)
	assert.Equal(t, []string{"wt2"}, w.targets(t))
	assert.Equal(t, thread.ID("own"), w.repo.tree.ParentThread("wt"))
}

func rowsWorld() *moveWorld {
	w := newMoveWorld(
		[]domainfolder.Folder{
			atPath(ownedBy("repo", "", gitOwner, "repo:/r"), "/r"),
			atPath(madeFor("git", "wt", "repo"), "/w"),
			atPath(madeFor("own", "wt2", "repo"), "/w2"),
		},
		map[thread.ID]domainfolder.Placement{
			"talk": {Folder: "repo"},
			"git":  {Folder: "wt"},
			"own":  {Folder: "wt2"},
		},
	)
	w.extensions.rules["wt"] = reparentOnMove()
	w.extensions.onAction = w.replayOntoWt2
	return w
}

func madeFor(
	owns thread.ID,
	id string,
	parent string,
) domainfolder.Folder {
	stored := ownedBy(id, parent, gitOwner, "wt:"+id)
	return domainfolder.Restore(stored, stored.Owner(), owns)
}

func (w *moveWorld) replayOntoWt2() {
	stored, _ := w.repo.tree.Folder("wt")
	replayed, err := w.repo.tree.Update("wt", tree.Update{Rev: stored.Rev, Parent: "wt2", Path: stored.Path, State: stored.State})
	if err == nil {
		w.repo.tree = replayed
	}
}

func (w *moveWorld) targets(
	t *testing.T,
) (
	targets []string,
) {
	t.Helper()
	for _, call := range w.extensions.calls {
		target, named := mustJSON(t, call.values)["to-folder-id"].(string)
		require.True(t, named)
		targets = append(targets, target)
	}
	return targets
}
