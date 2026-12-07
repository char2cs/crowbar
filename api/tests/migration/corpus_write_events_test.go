package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTreesAreSeededOncePerSpaceAndOncePlaced(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	events := storedEvents(t, stateFile(home, "events", "tree.db"))
	require.Len(t, events, counts.Spaces-counts.OutsidePathRepos+1)
	var nodes, placements int
	for _, event := range events {
		nodes += len(patchedField(t, event, "/nodes"))
		placements += len(patchedField(t, event, "/chats"))
	}
	require.Equal(t, counts.Threads+counts.Skipped, placements)
	require.Greater(t, nodes, counts.Repos)
}

func TestSnapshotStoresStartEmpty(t *testing.T) {
	t.Parallel()
	home, _ := smallCorpus(t)
	for _, name := range []string{"workspace", "agent_chat", "tree", "review_thread"} {
		require.Equal(t, 0, count(t, stateFile(home, "events", name+"_snapshots.db"), "SELECT COUNT(*) FROM snapshots"))
	}
}
