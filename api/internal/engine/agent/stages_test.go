package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestStages_DescriptorsAndLevelsAreBuiltFromTheHome(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	d, err := stages.Descriptors.Get(t.Context(), claude, nil)

	require.NoError(t, err)
	assert.Equal(t, claude, d.ID)
	assert.Equal(t, "high", stages.Levels.Resolve([]string{"high"}, "high"))
	assert.NotEmpty(t, permission.PermissionLevels())
}
