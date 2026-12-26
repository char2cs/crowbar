package selection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
)

func TestSelectionApply_ADialedProviderNeedsNoModelOrEffortApply(t *testing.T) {
	d := dialedSelection(map[string]any{"model": "{model}", "effort": "{effort}"})

	assert.Empty(t, d.Model.Apply)
	require.NoError(t, rule.Apply(d))
}
