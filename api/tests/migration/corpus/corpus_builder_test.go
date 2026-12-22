package corpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestBuilderMintsUniqueIdentifiers(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	cases := []struct {
		name  string
		path  []string
		table string
	}{
		{"chats", []string{"store", "agent_chat.db"}, "agent_chats_read"},
		{"workspaces", []string{"store", "workspace.db"}, "read_workspaces"},
		{"reviews", []string{"store", "review_thread.db"}, "read_review_threads"},
		{"projects", []string{"view.db"}, "projects"},
		{"repositories", []string{"view.db"}, "repositories"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := probe.StateFile(home, tc.path...)
			total := probe.Count(t, path, "SELECT COUNT(*) FROM "+tc.table)
			distinct := probe.Count(t, path, "SELECT COUNT(DISTINCT id) FROM "+tc.table)
			require.Positive(t, total)
			require.Equal(t, total, distinct)
		})
	}
}
