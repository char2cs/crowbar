package substrate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
)

func TestDiscoveryStages_SlashProberRefusesADescriptorWithoutACatalog(t *testing.T) {
	stages := newDiscovery(t, descriptor.New(t.TempDir()))

	_, err := stages.Slash.Probe(t.Context(), &descriptor.Descriptor{ID: "bare"}, discovery.ModelProbeOptions{})

	require.ErrorIs(t, err, discovery.ErrCatalogUnsupported)
}

func TestDiscoveryStages_InventoryServesTheDeclaredModelsOfAStaticDescriptor(t *testing.T) {
	stages := newDiscovery(t, descriptor.New(t.TempDir()))
	d := &descriptor.Descriptor{ID: "bare", Model: &descriptor.ModelSpec{Available: []string{"a", "b"}}}

	assert.Equal(t, []string{"a", "b"}, stages.Inventory.Models(d))
	assert.Empty(t, stages.Live.Models("bare"))
}
