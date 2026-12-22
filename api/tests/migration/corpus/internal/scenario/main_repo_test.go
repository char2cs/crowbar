package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestBranchShapesAreAllPresent(t *testing.T) {
	t.Parallel()
	_, counts := probe.Small(t)
	cases := []struct {
		name string
		got  int
		want int
	}{
		{"import-locked branch", counts.ImportLocked, 1},
		{"held placeholders", counts.HeldPlaceholders, 2},
		{"unheld placeholders", counts.UnheldPlaceholders, 2},
		{"tombstones", counts.Tombstones, 2},
		{"tombstone with a worktree", counts.HiddenTombstones, 1},
		{"worktree whose path is gone", counts.Detached, 1},
		{"hand-offs", counts.HandOffs, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.got)
		})
	}
}
