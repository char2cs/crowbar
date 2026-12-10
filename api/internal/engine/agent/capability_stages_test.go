package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCapabilityStages_ContextResolvesTheThreadsRecordAndProviderDescriptor(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	view, err := agent.StagesOf(w.agent).Capabilities.Of(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "t1", view.Record.ID)
	assert.Equal(t, claude, view.Descriptor.ID)
}

func TestCapabilityStages_ContextRefusesAThreadThatDoesNotExist(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Capabilities.Of(t.Context(), "gone")

	require.Error(t, err)
}
