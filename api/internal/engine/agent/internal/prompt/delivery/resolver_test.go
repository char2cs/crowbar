package delivery_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestResolverPlansTheProvidersPromptDelivery(t *testing.T) {
	tests := []struct {
		name         string
		provider     string
		wantSteps    bool
		wantProvider string
	}{
		{"a terminal provider gets prompt steps", "claude", true, "claude"},
		{"an api provider gets none", "hermes", false, "hermes"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, tc.provider)
			w.Live.Remove(world.RunnerOne)

			planned, err := w.Prompt.PlanDelivery(t.Context(), world.ThreadID, tc.provider)

			require.NoError(t, err)
			assert.Equal(t, tc.wantProvider, planned.Provider)
			assert.Equal(t, tc.wantSteps, len(planned.Steps) > 0)
			assert.False(t, planned.Resuming)
		})
	}
}
