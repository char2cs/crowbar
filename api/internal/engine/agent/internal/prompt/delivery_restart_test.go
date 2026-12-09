package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendRestartsOnlyWhereTheProviderDeclaresTheRestartStrategyOrTheSelectionChanged(t *testing.T) {
	cases := []struct {
		name     string
		strategy string
		model    string
		restarts bool
	}{
		{"restart strategy", "restart_tui", "", true},
		{"another strategy and no change", "hotswap", "", false},
		{"another strategy and a changed model", "hotswap", "opus", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Strategy = tc.strategy
			record := w.records.rows[threadID]
			record.Model = tc.model
			w.records.rows[threadID] = record

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			if tc.restarts {
				require.NoError(t, err)
				assert.Len(t, w.spawner.inputs, 1)
				return
			}
			require.ErrorIs(t, err, prompt.ErrUnsupported)
			assert.Empty(t, w.spawner.inputs)
		})
	}
}
