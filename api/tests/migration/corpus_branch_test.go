package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEveryBranchHasAnOwningThread(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	owners := count(t, stateFile(home, "store", "agent_chat.db"),
		"SELECT COUNT(*) FROM agent_chats_read WHERE json_extract(CAST(data AS TEXT), '$.ownsWorkspace') = 1")
	branches := counts.Worktrees + counts.HeldPlaceholders + counts.UnheldPlaceholders + counts.Tombstones
	require.Equal(t, branches, owners)
}
