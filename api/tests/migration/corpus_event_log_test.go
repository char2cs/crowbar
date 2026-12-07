package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEventsAreStoredAsAddPatchesByAggregate(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	workspaces := counts.Spaces - counts.OutsidePathRepos + counts.DefaultCheckouts + counts.Worktrees +
		counts.HeldPlaceholders + counts.UnheldPlaceholders + 2*counts.Tombstones
	cases := []struct {
		name   string
		file   string
		schema int
		events int
	}{
		{"workspaces", "workspace.db", 2, workspaces},
		{"chats", "agent_chat.db", 1, counts.Threads + counts.Skipped},
		{"reviews", "review_thread.db", 1, counts.ReviewThreads},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requireCreationEvents(t, stateFile(home, "events", tc.file), tc.schema, tc.events)
		})
	}
}

func requireCreationEvents(
	t *testing.T,
	path string,
	schema int,
	want int,
) {
	t.Helper()
	events := storedEvents(t, path)
	require.Len(t, events, want)
	for _, event := range events {
		require.Equal(t, schema, event.Schema)
		require.NotEmpty(t, event.Patches)
		requireAddPatches(t, event)
	}
}

func requireAddPatches(
	t *testing.T,
	event storedEvent,
) {
	t.Helper()
	for _, patch := range event.Patches {
		require.Equal(t, "add", patch.Op)
	}
}

func TestEventAggregatesAreKeyedByEntityID(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	path := stateFile(home, "events", "agent_chat.db")
	require.Equal(t, counts.Threads+counts.Skipped, count(t, path, "SELECT COUNT(DISTINCT aggregate_id) FROM events WHERE aggregate_id LIKE 'events:%'"))
	require.Equal(t, 0, count(t, path, "SELECT COUNT(*) FROM events WHERE version <> 1"))
	require.Equal(t, 3, count(t, path, "SELECT COUNT(*) FROM sqlite_master WHERE name IN ('events', 'receipts', 'deliveries')"))
}
