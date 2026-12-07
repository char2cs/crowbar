package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestSlashCatalogSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var catalog spec.SlashCatalogSpec

	assert.Equal(t, spec.DefaultCatalogTimeoutMS, catalog.EffectiveTimeoutMS())
	assert.Equal(t, spec.DefaultCatalogMaxStdoutBytes, catalog.EffectiveMaxStdoutBytes())
	assert.Equal(t, spec.DefaultCatalogMaxStderrBytes, catalog.EffectiveMaxStderrBytes())
	assert.Equal(t, spec.DefaultCatalogMaxItems, catalog.EffectiveMaxItems())
}

func TestSlashCatalogSpec_DeclaredBoundsWin(t *testing.T) {
	catalog := spec.SlashCatalogSpec{TimeoutMS: 1, MaxStdoutBytes: 2, MaxStderrBytes: 3, MaxItems: 4}

	assert.Equal(t, 1, catalog.EffectiveTimeoutMS())
	assert.Equal(t, 2, catalog.EffectiveMaxStdoutBytes())
	assert.Equal(t, 3, catalog.EffectiveMaxStderrBytes())
	assert.Equal(t, 4, catalog.EffectiveMaxItems())
}
