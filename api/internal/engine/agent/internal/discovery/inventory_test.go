package discovery_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

var (
	_ provider.ModelInventory  = (*discovery.Inventory)(nil)
	_ provider.EffortInventory = (*discovery.Inventory)(nil)
)

func TestInventory_AProviderThatDiscoversAnswersFromTheLiveCatalogue(t *testing.T) {
	live := newDiscovery(newExecutor(t), nil, newMemoryStore())
	codex := loadDescriptor(t, "codex")
	live.Refresh(context.Background(), codex, t.TempDir())
	awaitModels(t, live, "codex", []string{"m1", "m2"})
	live.Close()
	inventory := discovery.NewInventory(live, "", nil)

	assert.Equal(t, []string{"m1", "m2"}, inventory.Models(codex))
	assert.Equal(t, []string{"low", "high"}, inventory.Efforts(codex, "m1"))
	assert.Equal(t, "low", inventory.DefaultEffort(codex, "m1"))
	assert.Empty(t, inventory.DefaultModel(codex))
}

func TestInventory_AProviderThatDoesNotDiscoverAnswersFromItsDescriptor(t *testing.T) {
	claude := &descriptor.Descriptor{ID: "static", Model: &descriptor.ModelSpec{Available: []string{"sonnet", "opus"}}}
	live := newDiscovery(newExecutor(t), nil, newMemoryStore())
	inventory := discovery.NewInventory(live, "", nil)

	assert.Equal(t, []string{"sonnet", "opus"}, inventory.Models(claude))
	assert.Equal(t, discovery.Efforts(claude, "sonnet"), inventory.Efforts(claude, "sonnet"))
	assert.Empty(t, inventory.DefaultModel(claude))
	assert.Empty(t, inventory.DefaultEffort(claude, "sonnet"))
}

func TestInventory_WithoutALiveCatalogueEveryProviderAnswersFromItsDescriptor(t *testing.T) {
	codex := loadDescriptor(t, "codex")
	inventory := discovery.NewInventory(nil, "", nil)

	assert.Equal(t, discovery.Models(codex), inventory.Models(codex))
	assert.Empty(t, inventory.DefaultModel(codex))
}
