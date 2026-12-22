package corpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestEveryBranchHasAnOwningThread(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	owners := probe.Count(t, probe.StateFile(home, "store", "agent_chat.db"),
		"SELECT COUNT(*) FROM agent_chats_read WHERE json_extract(CAST(data AS TEXT), '$.ownsWorkspace') = 1")
	branches := counts.Worktrees + counts.HeldPlaceholders + counts.UnheldPlaceholders + counts.Tombstones
	require.Equal(t, branches, owners)
}
