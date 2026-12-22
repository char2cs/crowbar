package migration_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration"
)

func TestPopulateNeedsRoomForEveryShape(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		threads int
	}{
		{"zero threads", 0},
		{"one thread", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := migration.GenerateCorpus(t.Context(), t.TempDir(), plan.Spec{Seed: 1, Threads: tc.threads})
			require.ErrorIs(t, err, migration.ErrCorpusTooSmall)
		})
	}
}

func TestPopulateAcceptsTheFixedShapesAlone(t *testing.T) {
	t.Parallel()
	_, enough := smallCorpus(t)
	_, counts := generated(t, plan.Spec{Seed: 1, Threads: enough.Threads - 1})
	require.Equal(t, enough.Threads-1, counts.Threads)
}
