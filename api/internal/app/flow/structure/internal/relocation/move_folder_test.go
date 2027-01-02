package relocation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	crossText     = "This row can't be moved there."
	cycleText     = "A row can't be moved inside itself"
	notHolderText = "That row can't hold this one"
	reparentRule  = "git.reparent"
)

func reparentOnMove() []shape.ConstraintRule {
	return []shape.ConstraintRule{{On: "move", Effect: "run", Then: reparentRule}}
}

func dragWorld() *moveWorld {
	w := newMoveWorld(
		[]domainfolder.Folder{
			user("plain", ""),
			user("uin", "plain"),
			user("outside", ""),
			atPath(ownedBy("repo", "", gitOwner, "repo:/r"), "/r"),
			atPath(ownedBy("wt", "repo", gitOwner, "wt:/w"), "/w"),
			atPath(ownedBy("wt2", "repo", gitOwner, "wt:/w2"), "/w2"),
			user("ufolder", "repo"),
			user("ufolder2", "repo"),
			user("inwt2", "wt2"),
			ownedBy("repo2", "plain", gitOwner, "repo:/r2"),
			ownedBy("other", "", otherOwner, "other:/o"),
		},
		map[thread.ID]domainfolder.Placement{"t1": {Folder: ""}},
	)
	w.extensions.rules["wt"] = reparentOnMove()
	return w
}

func TestMoveFolder_DragRules(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		parent    string
		wantTrace []string
		wantCode  problem.Code
		wantText  string
		wantCalls int
	}{
		{"user folder between two places outside owned folders", "uin", "", []string{"move:uin>"}, "", "", 0},
		{"user folder inside the same owned folder", "ufolder", "ufolder2", []string{"move:ufolder>ufolder2"}, "", "", 0},
		{"user folder into an owned folder", "uin", "repo", nil, problem.TreeCrossContext, crossText, 0},
		{"user folder out of an owned folder", "ufolder", "", nil, problem.TreeCrossContext, crossText, 0},
		{"user folder from one owned folder to another", "ufolder", "repo2", nil, problem.TreeCrossContext, crossText, 0},
		{"owned root to Space level", "repo2", "", []string{"move:repo2>"}, "", "", 0},
		{"owned root into a user folder outside any owned folder", "repo", "outside", []string{"move:repo>outside"}, "", "", 0},
		{"owned root into another owner's folder", "repo", "other", nil, problem.TreeCrossContext, crossText, 0},
		{"owned non-root into a folder of the same owner", "wt", "wt2", []string{"move:wt>wt2"}, "", "", 1},
		{"owned non-root into a user folder in the same root", "wt", "ufolder", []string{"move:wt>ufolder"}, "", "", 0},
		{"owned non-root into a user folder of another branch", "wt", "inwt2", []string{"move:wt>inwt2"}, "", "", 1},
		{"owned non-root into another owner's folder", "wt", "other", nil, problem.TreeCrossContext, crossText, 0},
		{"owned non-root into a user folder outside its root", "wt", "outside", nil, problem.TreeCrossContext, crossText, 0},
		{"a row can't move inside itself", "plain", "uin", nil, problem.TreeCycle, cycleText, 0},
		{"a folder can't sit under a thread", "plain", "t1", nil, problem.TreeNotAContainer, notHolderText, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: tc.id, Parent: tc.parent})

			expectOutcome(t, err, tc.wantCode, tc.wantText)
			assert.Equal(t, tc.wantTrace, w.repo.trace)
			assert.Len(t, w.extensions.calls, tc.wantCalls)
		})
	}
}

func TestMoveFolder_RefusalTextNamesNeitherGitNorFolder(t *testing.T) {
	w := dragWorld()

	_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "uin", Parent: "repo"})

	require.Error(t, err)
	assert.Equal(t, crossText, problem.Of(err).Message)
}

func TestMoveFolder_ReorderInTheSameParentIsNeverConstrained(t *testing.T) {
	tests := []struct {
		name  string
		rules []shape.ConstraintRule
	}{
		{"a run rule", reparentOnMove()},
		{"a deny rule", []shape.ConstraintRule{{On: "move", Effect: "deny", Reason: lockReason}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.rules["wt"] = tc.rules

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "wt", Parent: "repo", Index: 1})

			require.NoError(t, err)
			assert.Equal(t, []string{"move:wt>repo"}, w.repo.trace)
			assert.Empty(t, w.extensions.calls)
		})
	}
}

func TestMoveFolder_WorkingThreadRefusesTheDrag(t *testing.T) {
	w := dragWorld()
	w.repo.tree = tree.Load(spaceID, w.repo.tree.Folders(), map[thread.ID]domainfolder.Placement{"busy": {Folder: "ufolder"}})
	w.working["busy"] = true

	_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "ufolder", Parent: "ufolder2"})

	require.Error(t, err)
	assert.Equal(t, problem.TreeSubtreeWorking, problem.CodeOf(err))
	assert.Empty(t, w.repo.trace)
}

func TestMoveFolder_SourceErrorsSurface(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*moveWorld)
		id      string
	}{
		{"tree", func(w *moveWorld) { w.repo.err = errBoom }, "wt"},
		{"constraints", func(w *moveWorld) { w.extensions.constraintErr = errBoom }, "wt"},
		{"space", func(w *moveWorld) { w.spaces.err = errBoom }, "wt"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			tc.breakIt(w)

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: tc.id, Parent: "inwt2"})

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func TestMoveFolder_UnknownFolderIsNotFound(t *testing.T) {
	w := dragWorld()

	_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "nope", Parent: ""})

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestMoveFolder_OwnerOffKeepsOwnedRowsStill(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		parent string
	}{
		{"an owned folder", "wt", "ufolder"},
		{"a drop into an owned folder", "ufolder2", "ufolder"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.on = ownersOn(otherOwner)

			_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: tc.id, Parent: tc.parent})

			require.Error(t, err)
			require.ErrorIs(t, err, refusal.ErrOwnerOff)
			assert.Empty(t, w.repo.trace)
			assert.Empty(t, w.extensions.calls)
		})
	}
}
