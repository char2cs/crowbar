package corpus_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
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
			_, err := corpus.Generate(t.Context(), t.TempDir(), plan.Spec{Seed: 1, Threads: tc.threads})
			require.ErrorIs(t, err, corpus.ErrTooSmall)
		})
	}
}

func TestPopulateAcceptsTheFixedShapesAlone(t *testing.T) {
	t.Parallel()
	_, enough := probe.Small(t)
	_, counts := probe.Generate(t, plan.Spec{Seed: 1, Threads: enough.Threads - 1})
	require.Equal(t, enough.Threads-1, counts.Threads)
}

func TestMinThreadsIsTheSmallestCorpusThatGenerates(t *testing.T) {
	t.Parallel()
	fewest := corpus.MinThreads(1)
	_, counts := probe.Generate(t, plan.Spec{Seed: 1, Threads: fewest})
	require.Equal(t, fewest, counts.Threads)

	_, err := corpus.Generate(t.Context(), t.TempDir(), plan.Spec{Seed: 1, Threads: fewest - 1})

	require.ErrorIs(t, err, corpus.ErrTooSmall)
}
