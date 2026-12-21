package agent_test

import (
	"testing"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
)

func TestSelectionPlan_StepsAreTheDescriptorsInjectSteps(t *testing.T) {
	w := newWorld(t)
	d, err := agent.StagesOf(w.agent).Descriptors.Get(t.Context(), claude, nil)
	require.NoError(t, err)
	plan := agent.NewSelectionPlan(w.agent)
	selection := modelselection.Selection{Model: "sonnet", Effort: "high"}

	steps := plan.Steps(d, selection)
	apiSteps := plan.APISteps(d, selection)
	resolved := plan.Resolve(d, selection)

	assert.Len(t, steps, len(discovery.Steps(d, discovery.Selection(selection))))
	assert.Len(t, apiSteps, len(discovery.APISteps(d, discovery.Selection(selection))))
	assert.Equal(t, "sonnet", resolved.Model)
}
