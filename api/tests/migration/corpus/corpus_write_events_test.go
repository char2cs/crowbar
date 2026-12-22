package corpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestTreesAreSeededOncePerSpaceAndOncePlaced(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	events := probe.StoredEvents(t, probe.StateFile(home, "events", "tree.db"))
	require.Len(t, events, counts.Spaces-counts.OutsidePathRepos+1)
	var nodes, placements int
	for _, event := range events {
		nodes += len(probe.PatchedField(t, event, "/nodes"))
		placements += len(probe.PatchedField(t, event, "/chats"))
	}
	require.Equal(t, counts.Threads+counts.Skipped, placements)
	require.Greater(t, nodes, counts.Repos)
}

func TestSnapshotStoresStartEmpty(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	for _, name := range []string{"workspace", "agent_chat", "tree", "review_thread"} {
		require.Equal(t, 0, probe.Count(t, probe.StateFile(home, "events", name+"_snapshots.db"), "SELECT COUNT(*) FROM snapshots"))
	}
}
