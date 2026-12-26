package modelspec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
)

func TestModelManifestSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var manifest modelspec.ManifestSpec

	assert.Equal(t, modelspec.DefaultModelManifestTimeoutMS, manifest.EffectiveTimeoutMS())
	assert.Equal(t, modelspec.DefaultModelManifestTTLMS, manifest.EffectiveTTLMS())
}

func TestModelManifestSpec_DeclaredBoundsWin(t *testing.T) {
	manifest := modelspec.ManifestSpec{TimeoutMS: 21, TTLMS: 22}

	assert.Equal(t, 21, manifest.EffectiveTimeoutMS())
	assert.Equal(t, 22, manifest.EffectiveTTLMS())
}
