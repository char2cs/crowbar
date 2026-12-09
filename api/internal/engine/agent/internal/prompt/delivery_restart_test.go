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
		check    func(*testing.T, *world, error)
	}{
		{"restart strategy", "restart_tui", "", assertRestarted},
		{"another strategy and no change", "hotswap", "", assertUnsupported},
		{"another strategy and a changed model", "hotswap", "opus", assertRestarted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Strategy = tc.strategy
			record := w.records.rows[threadID]
			record.Model = tc.model
			w.records.rows[threadID] = record

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			tc.check(t, w, err)
		})
	}
}

func assertRestarted(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Len(t, w.spawner.inputs, 1)
}

func assertUnsupported(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, prompt.ErrUnsupported)
	assert.Empty(t, w.spawner.inputs)
}
