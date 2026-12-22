package history_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestThreadsAreStoredAsChatsInTheirWorkspaces(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	chats := probe.StateFile(home, "store", "agent_chat.db")
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"every chat", "SELECT COUNT(*) FROM agent_chats_read", counts.Threads + counts.Skipped},
		{"terminal chats", "SELECT COUNT(*) FROM agent_chats_read WHERE json_extract(CAST(data AS TEXT), '$.surface') = 'terminal'", counts.TerminalThreads},
		{"hermes chats", "SELECT COUNT(*) FROM agent_chats_read WHERE json_extract(CAST(data AS TEXT), '$.providerId') = 'hermes'", 1},
		{"nested chats", "SELECT COUNT(*) FROM agent_chats_read AS child JOIN agent_chats_read AS parent ON parent.id = json_extract(CAST(child.data AS TEXT), '$.parentId')", counts.NestedChats},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, probe.Count(t, chats, tc.query))
		})
	}
}

func TestChatEventsCarryParentAndOrder(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	events := probe.StoredEvents(t, probe.StateFile(home, "events", "agent_chat.db"))
	require.Len(t, events, counts.Threads+counts.Skipped)
	for _, event := range events {
		paths := map[string]bool{}
		for _, patch := range event.Patches {
			paths[patch.Path] = true
		}
		require.True(t, paths["/order"], event.Name)
		require.True(t, paths["/workspaceId"], event.Name)
	}
}
