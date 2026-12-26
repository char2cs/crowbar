package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

func TestDescriptorPlans_RestartsOnlyWhenTheLaunchedSelectionDiffers(t *testing.T) {
	d, err := lookup.NewDescriptors(descriptor.New(t.TempDir())).Get(t.Context(), "claude")
	require.NoError(t, err)
	plans := dispatch.NewDescriptorPlans()
	same := selection.Selection{Model: "sonnet", Effort: "high"}

	assert.False(t, plans.RestartRequired(d, same, same))
	assert.True(t, plans.RestartRequired(d, same, selection.Selection{Model: "opus", Effort: "high"}))
	arg, ok := plans.ResumeArg(d)
	assert.True(t, ok)
	assert.NotEmpty(t, arg)
}
