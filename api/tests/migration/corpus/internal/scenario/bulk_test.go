package scenario_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/stretchr/testify/require"
)

func TestBulkFillsTheRequestedThreadCount(t *testing.T) {
	t.Parallel()
	_, fixed := probe.Small(t)
	cases := []struct {
		name    string
		threads int
	}{
		{"just the shapes", fixed.Threads - 1},
		{"a few more", fixed.Threads + 7},
		{"enough for worktrees", fixed.Threads + 3*100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, counts := probe.Generate(t, plan.Spec{Seed: 3, Threads: tc.threads})
			require.Equal(t, tc.threads, counts.Threads)
			require.Equal(t, counts.Threads, counts.Placements)
		})
	}
}
