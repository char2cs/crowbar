package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestToolsFollowEnablement(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)

	require.NoError(t, e.enroll("1.0.0"))
	tools := e.registry.Tools(gitID)
	require.Len(t, tools, 8)
	assert.Equal(t, "branch_out", tools[0].Name)
	assert.JSONEq(t, baseSchema, string(tools[0].Schema))
	assert.True(t, tools[5].ReadOnly)
	assert.Equal(t, registry.ToolSelection{Included: []string{"git"}}, e.registry.Hermes([]string{"git"}))

	require.NoError(t, e.registry.Disable(ctx, gitID))
	assert.Empty(t, e.registry.Tools(gitID))
	assert.Empty(t, e.registry.Hermes([]string{"git"}).Included)

	require.NoError(t, e.registry.Enable(ctx, gitID))
	assert.Len(t, e.registry.Tools(gitID), 8)

	require.NoError(t, e.registry.Disable(ctx, gitID))
	assert.Empty(t, e.registry.Tools(gitID))
}

func TestHermesLeavesWhatDoesNotFit(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	selection := e.registry.Hermes([]string{"other", "git"})

	assert.Equal(t, []string{"git"}, selection.Included)
	assert.Empty(t, selection.Left)
}
