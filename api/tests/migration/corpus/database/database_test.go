package database_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/char2cs/crowbar/api/tests/migration/corpus"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/stretchr/testify/require"
)

func TestGenerateFailsWhenTheHomeCannotBeWritten(t *testing.T) {
	t.Parallel()
	blocker := filepath.Join(t.TempDir(), "occupied")
	require.NoError(t, os.WriteFile(blocker, []byte("file"), 0o600))
	_, err := corpus.Generate(t.Context(), blocker, plan.Spec{Seed: 1, Threads: probe.SmallThreads})
	require.Error(t, err)
}

func TestEveryDatabaseIsClosedAndComplete(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	for _, name := range []string{"workspace", "agent_chat", "tree", "review_thread"} {
		for _, suffix := range []string{"", "_snapshots"} {
			path := probe.StateFile(home, "events", name+suffix+".db")
			_, err := os.Stat(path)
			require.NoError(t, err, path)
			_, err = os.Stat(path + "-wal")
			require.ErrorIs(t, err, os.ErrNotExist)
		}
	}
}
