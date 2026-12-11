package structure_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestMoveFolder_NoMoveRuleMovesInCore(t *testing.T) {
	tests := []struct {
		name  string
		rules []extension.ConstraintRule
	}{
		{"no rules", nil},
		{"only a file-write deny", []extension.ConstraintRule{{On: "file-write", Effect: "deny", Reason: lockReason}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.rules["wt"] = tc.rules

			_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: "wt", Parent: "ufolder"})

			require.NoError(t, err)
			assert.Equal(t, []string{"move:wt>ufolder"}, w.repo.trace)
			assert.Empty(t, w.extensions.calls)
		})
	}
}

func TestMoveFolder_DenyWinsOverRunWhateverTheOrder(t *testing.T) {
	deny := extension.ConstraintRule{On: "move", Effect: "deny", Reason: lockReason}
	run := extension.ConstraintRule{On: "move", Effect: "run", Then: reparentRule}
	for _, rules := range [][]extension.ConstraintRule{{run, deny}, {deny, run}} {
		w := dragWorld()
		w.extensions.rules["wt"] = rules

		_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: "wt", Parent: "wt2"})

		require.ErrorIs(t, err, structure.ErrMoveRefused)
		assert.Empty(t, w.extensions.calls)
	}
}
