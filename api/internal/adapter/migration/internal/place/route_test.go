package place

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestViewTargets(t *testing.T) {
	targets, err := ViewTargets()

	require.NoError(t, err)
	tests := []struct {
		table string
		want  string
	}{
		{"projects", SpaceFile},
		{"clients", ClientFile},
		{"operations", ""},
		{"terminal_profiles", TerminalFile},
		{"terminal_sessions", ""},
		{"agent_provider_preferences", AgentsFile},
		{"agent_chat_telemetry", AgentsFile},
		{"repositories", ""},
	}
	for _, tt := range tests {
		t.Run(tt.table, func(t *testing.T) {
			assert.Equal(t, tt.want, targets[tt.table])
		})
	}
}
