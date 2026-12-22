package database_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestReadTablesCarryTheirKeysAndIndexes(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	workspaces := counts.Spaces - counts.OutsidePathRepos + counts.DefaultCheckouts + counts.Worktrees +
		counts.HeldPlaceholders + counts.UnheldPlaceholders + counts.Tombstones
	cases := []struct {
		name  string
		file  string
		query string
		want  int
	}{
		{"workspace rows", "workspace.db", "SELECT COUNT(*) FROM read_workspaces", workspaces},
		{"chat index", "agent_chat.db", "SELECT COUNT(*) FROM sqlite_master WHERE name = 'idx_agent_chats_read_workspace_id'", 1},
		{"chat rows keyed by workspace", "agent_chat.db", "SELECT COUNT(*) FROM agent_chats_read WHERE workspace_id <> ''", counts.Threads + counts.Skipped},
		{"review rows", "review_thread.db", "SELECT COUNT(*) FROM read_review_threads", counts.ReviewThreads},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, probe.Count(t, probe.StateFile(home, "store", tc.file), tc.query))
		})
	}
}
