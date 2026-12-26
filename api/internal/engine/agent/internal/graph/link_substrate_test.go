package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestStages_DescriptorsAndLevelsAreBuiltFromTheHome(t *testing.T) {
	built := build(t)

	d, err := built.Descriptors.Get(t.Context(), "claude", nil)

	require.NoError(t, err)
	assert.Equal(t, "claude", d.ID)
	assert.Equal(t, "high", built.Levels.Resolve([]string{"high"}, "high"))
	assert.NotEmpty(t, setting.PermissionLevels())
}
