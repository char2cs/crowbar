package corpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestViewHoldsEveryGlobalTable(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	view := probe.StateFile(home, "view.db")
	tables := []string{
		"projects", "repositories", "clients", "terminal_profiles", "terminal_sessions",
		"agent_provider_preferences", "agent_permission_defaults", "agent_model_manifest_fetches",
		"agent_chat_telemetry", "operations",
	}
	for _, table := range tables {
		t.Run(table, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, 1, probe.Count(t, view, "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table))
		})
	}
	require.Equal(t, counts.FailedOperations+counts.DroppedOperations, probe.Count(t, view, "SELECT COUNT(*) FROM operations"))
}
