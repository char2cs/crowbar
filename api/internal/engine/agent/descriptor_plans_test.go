package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestDescriptorPlans_RestartsOnlyWhenTheLaunchedSelectionDiffers(t *testing.T) {
	w := newWorld(t)
	d, err := agent.StagesOf(w.agent).Descriptors.Get(t.Context(), claude, nil)
	require.NoError(t, err)
	plans := agent.NewDescriptorPlans()
	same := selection.Selection{Model: "sonnet", Effort: "high"}

	assert.False(t, plans.RestartRequired(d, same, same))
	assert.True(t, plans.RestartRequired(d, same, selection.Selection{Model: "opus", Effort: "high"}))
	arg, ok := plans.ResumeArg(d)
	assert.True(t, ok)
	assert.NotEmpty(t, arg)
}
