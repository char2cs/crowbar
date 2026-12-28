package modelcatalog_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog/lookup"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInventorying_AProviderThatDiscoversAnswersFromTheLiveCatalogue(t *testing.T) {
	live := newCatalog(twoModels)
	codex := discovering()
	live.Refresh(context.Background(), codex, t.TempDir())
	awaitModels(t, live, []string{"m1", "m2"})
	live.Close()
	inventory := modelcatalog.NewInventory(live, "", nil)

	assert.Equal(t, []string{"m1", "m2"}, inventory.Models(codex))
	assert.Equal(t, []string{"low", "high"}, inventory.Efforts(codex, "m1"))
	assert.Equal(t, "low", inventory.DefaultEffort(codex, "m1"))
	assert.Empty(t, inventory.DefaultModel(codex))
}

func TestInventorying_AProviderThatDoesNotDiscoverAnswersFromItsDescriptor(t *testing.T) {
	static := &descriptor.Descriptor{ID: "static", Model: &descriptor.ModelSpec{Available: []string{"sonnet", "opus"}}}
	inventory := modelcatalog.NewInventory(newCatalog(twoModels), "", nil)

	assert.Equal(t, []string{"sonnet", "opus"}, inventory.Models(static))
	assert.Equal(t, modelcatalog.Efforts(static, "sonnet"), inventory.Efforts(static, "sonnet"))
	assert.Empty(t, inventory.DefaultModel(static))
	assert.Empty(t, inventory.DefaultEffort(static, "sonnet"))
}

func TestInventorying_WithoutALiveCatalogueEveryProviderAnswersFromItsDescriptor(t *testing.T) {
	codex := discovering()
	inventory := modelcatalog.NewInventory(lookup.Discovery{}, "", nil)

	assert.Equal(t, modelcatalog.Models(codex), inventory.Models(codex))
	assert.Empty(t, inventory.DefaultModel(codex))
}

func TestInventorying_ForgetEmptiesTheLiveCatalogueOfOneProvider(t *testing.T) {
	home := t.TempDir()
	live := newCatalog(twoModels)
	codex := discovering()
	inventory := modelcatalog.NewInventory(live, home, nil)
	t.Cleanup(live.Close)
	<-live.Refresh(context.Background(), codex, home)
	require.NotEmpty(t, inventory.Models(codex))

	require.NoError(t, inventory.Forget("codex"))

	assert.Empty(t, inventory.Models(codex))
	require.NoError(t, modelcatalog.NewInventory(lookup.Discovery{}, home, nil).Forget("codex"))
}
