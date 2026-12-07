package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuilderMintsUniqueIdentifiers(t *testing.T) {
	t.Parallel()
	home, _ := smallCorpus(t)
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
			path := stateFile(home, tc.path...)
			total := count(t, path, "SELECT COUNT(*) FROM "+tc.table)
			distinct := count(t, path, "SELECT COUNT(DISTINCT id) FROM "+tc.table)
			require.Positive(t, total)
			require.Equal(t, total, distinct)
		})
	}
}
