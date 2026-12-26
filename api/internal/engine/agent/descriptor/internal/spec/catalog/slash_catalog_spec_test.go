package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

func TestSlashCatalogSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var slashCatalogSpec catalog.SlashCatalogSpec

	assert.Equal(t, catalog.DefaultCatalogTimeoutMS, slashCatalogSpec.EffectiveTimeoutMS())
	assert.Equal(t, catalog.DefaultCatalogMaxStdoutBytes, slashCatalogSpec.EffectiveMaxStdoutBytes())
	assert.Equal(t, catalog.DefaultCatalogMaxStderrBytes, slashCatalogSpec.EffectiveMaxStderrBytes())
	assert.Equal(t, catalog.DefaultCatalogMaxItems, slashCatalogSpec.EffectiveMaxItems())
}

func TestSlashCatalogSpec_DeclaredBoundsWin(t *testing.T) {
	slashCatalog := catalog.SlashCatalogSpec{TimeoutMS: 1, MaxStdoutBytes: 2, MaxStderrBytes: 3, MaxItems: 4}

	assert.Equal(t, 1, slashCatalog.EffectiveTimeoutMS())
	assert.Equal(t, 2, slashCatalog.EffectiveMaxStdoutBytes())
	assert.Equal(t, 3, slashCatalog.EffectiveMaxStderrBytes())
	assert.Equal(t, 4, slashCatalog.EffectiveMaxItems())
}
