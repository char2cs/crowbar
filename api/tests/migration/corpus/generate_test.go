package corpus_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/char2cs/crowbar/api/tests/migration/corpus"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	_ "github.com/glebarez/go-sqlite"
	"github.com/stretchr/testify/require"
)

func TestGenerateCorpus(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		first plan.Spec
		again plan.Spec
		same  bool
	}{
		{"same seed", plan.Spec{Seed: 7, Threads: probe.SmallThreads}, plan.Spec{Seed: 7, Threads: probe.SmallThreads}, true},
		{"other seed", plan.Spec{Seed: 7, Threads: probe.SmallThreads}, plan.Spec{Seed: 8, Threads: probe.SmallThreads}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			firstCounts, err := corpus.Generate(t.Context(), home, tc.first)
			require.NoError(t, err)
			before := probe.Digest(t, home)
			require.NoError(t, os.RemoveAll(home))
			againCounts, err := corpus.Generate(t.Context(), home, tc.again)
			require.NoError(t, err)
			require.Equal(t, tc.same, equalDigest(before, probe.Digest(t, home)))
			require.Equal(t, firstCounts, againCounts)
		})
	}
}

func equalDigest(
	left map[string]string,
	right map[string]string,
) bool {
	if len(left) != len(right) {
		return false
	}
	for name, sum := range left {
		if right[name] != sum {
			return false
		}
	}
	return true
}

func TestGenerateCorpusScalesByThreads(t *testing.T) {
	t.Parallel()
	home, counts := probe.Generate(t, plan.Spec{Seed: 2, Threads: probe.BigThreads})
	require.Equal(t, probe.BigThreads, counts.Threads)
	require.Equal(t, probe.BigThreads, probe.Count(t, filepath.Join(home, "state", "store", "agent_chat.db"), "SELECT COUNT(*) FROM agent_chats_read")-counts.Skipped)
}
