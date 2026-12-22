package launch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/launch"
	agentpermission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

func TestSelectionPlan_StepsAreTheDescriptorsInjectSteps(t *testing.T) {
	d, err := lookup.NewDescriptors(descriptor.New(t.TempDir())).Get(t.Context(), "claude")
	require.NoError(t, err)
	plan := launch.NewSelectionPlan(agentpermission.NewSelectionResolver(lookup.NewSelectionCatalog(), agentpermission.NewLevels(setting.PermissionLevels())))
	selection := modelselection.Selection{Model: "sonnet", Effort: "high"}

	steps := plan.Steps(d, selection)
	apiSteps := plan.APISteps(d, selection)
	resolved := plan.Resolve(d, selection)

	assert.Len(t, steps, len(discovery.Steps(d, discovery.Selection(selection))))
	assert.Len(t, apiSteps, len(discovery.APISteps(d, discovery.Selection(selection))))
	assert.Equal(t, "sonnet", resolved.Model)
}
