package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestSettingsRowsAreWrittenToTheView(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	view := probe.StateFile(home, "view.db")
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"provider preferences", "SELECT COUNT(*) FROM agent_provider_preferences", 3},
		{"disabled providers", "SELECT COUNT(*) FROM agent_provider_preferences WHERE disabled = 1", 1},
		{"clients", "SELECT COUNT(*) FROM clients", 2},
		{"revoked clients", "SELECT COUNT(*) FROM clients WHERE revoked_at IS NOT NULL", 1},
		{"permission default", "SELECT COUNT(*) FROM agent_permission_defaults", 1},
		{"manifest fetch", "SELECT COUNT(*) FROM agent_model_manifest_fetches", 1},
		{"telemetry", "SELECT COUNT(*) FROM agent_chat_telemetry", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, probe.Count(t, view, tc.query))
		})
	}
}
