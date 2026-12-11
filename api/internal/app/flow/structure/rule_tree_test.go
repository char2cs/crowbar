package structure_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

func TestMoveFolder_DropOutsideAnyOwnedRootOmitsTheOwnedKey(t *testing.T) {
	w := dragWorld()
	w.extensions.rules["repo"] = reparentOnMove()

	_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: "repo", Parent: "outside"})

	require.NoError(t, err)
	require.Len(t, w.extensions.calls, 1)
	assert.Equal(t, map[string]any{"to-folder-id": "outside", "index": float64(0)}, mustJSON(t, w.extensions.calls[0].values))
	assert.Equal(t, []string{"move:repo>outside"}, w.repo.trace)
}

func TestMoveThread_CwdSubtreeDecidesPlaceOrThreadMove(t *testing.T) {
	tests := []struct {
		name      string
		cwd       string
		parent    string
		wantTrace []string
		wantMoves int
	}{
		{"inside its cwd subtree", "/r", "wt", []string{"place:t1"}, 0},
		{"dropped on a thread that works at the Space root", "/r", "other", nil, 1},
		{"outside its cwd subtree", "/r", "elsewhere", nil, 1},
		{"Space level when the cwd is the Space root", spaceRoot, "", []string{"place:t1"}, 0},
		{"Space level when the cwd is a folder's path", "/r", "", nil, 1},
		{"a pending thread has no cwd yet", "", "wt", nil, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld(tc.cwd)

			err := w.mover().MoveThread(context.Background(), structure.MoveThreadRequest{Space: spaceID, ID: "t1", Parent: tc.parent, Index: 2, RequestID: "r1"})

			require.NoError(t, err)
			assert.Equal(t, tc.wantTrace, w.repo.trace)
			assert.Len(t, w.threads.moves, tc.wantMoves)
			assert.Empty(t, w.extensions.calls)
		})
	}
}
