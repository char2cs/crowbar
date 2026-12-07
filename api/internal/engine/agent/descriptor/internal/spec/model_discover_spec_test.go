package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestModelDiscoverSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var discover spec.ModelDiscoverSpec

	assert.Equal(t, spec.DefaultModelDiscoverTimeoutMS, discover.EffectiveTimeoutMS())
	assert.Equal(t, spec.DefaultModelDiscoverMaxStdoutBytes, discover.EffectiveMaxStdoutBytes())
}

func TestModelDiscoverSpec_DeclaredBoundsWin(t *testing.T) {
	discover := spec.ModelDiscoverSpec{TimeoutMS: 11, MaxStdoutBytes: 12}

	assert.Equal(t, 11, discover.EffectiveTimeoutMS())
	assert.Equal(t, 12, discover.EffectiveMaxStdoutBytes())
}
