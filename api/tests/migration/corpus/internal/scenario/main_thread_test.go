package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestThreadShapesAreAllPresent(t *testing.T) {
	t.Parallel()
	_, counts := probe.Small(t)
	cases := []struct {
		name string
		got  int
		want int
	}{
		{"pending branch-out", counts.PendingBranchOuts, 1},
		{"pending plain move", counts.PendingMoves, 1},
		{"workspace under a chat", counts.Flattened, 1},
		{"re-hung rows", counts.Rehung, 2},
		{"unknown shape", counts.UnknownShapes, 1},
		{"terminal threads", counts.TerminalThreads, 2},
		{"attachments", counts.Attachments, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.got)
		})
	}
}
