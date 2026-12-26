package splitviewdb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
)

func TestViewTargets(t *testing.T) {
	targets, err := ViewTargets()

	require.NoError(t, err)
	tests := []struct {
		table string
		want  string
	}{
		{"projects", location.SpaceFile},
		{"clients", location.ClientFile},
		{"operations", ""},
		{"terminal_profiles", location.TerminalFile},
		{"terminal_sessions", ""},
		{"agent_provider_preferences", location.AgentsFile},
		{"agent_chat_telemetry", location.AgentsFile},
		{"repositories", ""},
	}
	for _, tt := range tests {
		t.Run(tt.table, func(t *testing.T) {
			assert.Equal(t, tt.want, targets[tt.table])
		})
	}
}
