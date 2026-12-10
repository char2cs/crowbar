package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
)

func TestDiscoveryStages_SlashProberRefusesADescriptorWithoutACatalog(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Slash.Probe(t.Context(), &descriptor.Descriptor{ID: "bare"}, discovery.ModelProbeOptions{})

	require.ErrorIs(t, err, discovery.ErrCatalogUnsupported)
}

func TestDiscoveryStages_InventoryServesTheDeclaredModelsOfAStaticDescriptor(t *testing.T) {
	w := newWorld(t)
	d := &descriptor.Descriptor{ID: "bare", Model: &descriptor.ModelSpec{Available: []string{"a", "b"}}}

	assert.Equal(t, []string{"a", "b"}, agent.StagesOf(w.agent).Inventory.Models(d))
	assert.Empty(t, agent.StagesOf(w.agent).Discovery.Models("bare"))
}
