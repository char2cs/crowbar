package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestViewTargets(t *testing.T) {
	targets, err := viewTargets()

	require.NoError(t, err)
	tests := []struct {
		table string
		want  string
	}{
		{"projects", spaceFile},
		{"clients", clientFile},
		{"operations", operationFile},
		{"terminal_profiles", terminalFile},
		{"terminal_sessions", terminalFile},
		{"agent_provider_preferences", agentsFile},
		{"agent_chat_telemetry", agentsFile},
		{"repositories", ""},
	}
	for _, tt := range tests {
		t.Run(tt.table, func(t *testing.T) {
			assert.Equal(t, tt.want, targets[tt.table])
		})
	}
}
