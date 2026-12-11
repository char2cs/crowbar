package structure_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestMoveThread_WorkingThreadBlocksOnlyTheDragInsideItsCwd(t *testing.T) {
	tests := []struct {
		name     string
		parent   string
		wantCode problem.Code
		wantMove int
	}{
		{"inside the cwd subtree", "wt", problem.TreeSubtreeWorking, 0},
		{"outside it waits for the turn instead", "elsewhere", "", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld("/r")
			w.working["t1"] = true

			err := w.mover().MoveThread(context.Background(), structure.MoveThreadRequest{Space: spaceID, ID: "t1", Parent: tc.parent})

			expectOutcome(t, err, tc.wantCode, "")
			assert.Len(t, w.threads.moves, tc.wantMove)
		})
	}
}
