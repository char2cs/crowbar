package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestModelManifestSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var manifest spec.ModelManifestSpec

	assert.Equal(t, spec.DefaultModelManifestTimeoutMS, manifest.EffectiveTimeoutMS())
	assert.Equal(t, spec.DefaultModelManifestTTLMS, manifest.EffectiveTTLMS())
}

func TestModelManifestSpec_DeclaredBoundsWin(t *testing.T) {
	manifest := spec.ModelManifestSpec{TimeoutMS: 21, TTLMS: 22}

	assert.Equal(t, 21, manifest.EffectiveTimeoutMS())
	assert.Equal(t, 22, manifest.EffectiveTTLMS())
}
