package structure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
			[]string{"reorder:wt"},
		},
		{
			"drop into a user folder carries the nearest owned key",
			"ufolder",
			1,
			map[string]any{"to-folder-id": "ufolder", "to-owned-key": "repo:/r", "index": float64(1)},
			[]string{"move:wt>ufolder"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()

			_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: "wt", Parent: tc.parent, Index: tc.index})

			require.NoError(t, err)
			require.Len(t, w.extensions.calls, 1)
			call := w.extensions.calls[0]
			assert.Equal(t, gitOwner, call.owner)
			assert.Equal(t, reparentRule, call.action)
			assert.Equal(t, origin.UserOrigin(), call.origin)
			assert.Equal(t, spaceID, call.call.SpaceID)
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
		{"action ok", nil, []string{"reorder:wt"}},
		{"action refuses", errors.New("rebase conflict"), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.actionErr = tc.actionErr
			w.extensions.onAction = w.traceAction

			_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: "wt", Parent: "wt2"})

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

			_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: "wt", Parent: "wt2"})

			var refused structure.MoveRefused
			require.ErrorAs(t, err, &refused)
			require.ErrorIs(t, err, structure.ErrMoveRefused)
			assert.Equal(t, gitOwner, refused.Extension)
			assert.Contains(t, refused.Error(), tc.wantText)
			assert.Equal(t, problem.Forbidden, problem.CodeOf(err))
			assert.Empty(t, w.repo.trace)
			assert.Len(t, w.extensions.calls, tc.wantCalls)
		})
	}
}
