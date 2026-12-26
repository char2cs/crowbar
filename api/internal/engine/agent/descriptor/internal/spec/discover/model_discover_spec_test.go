package discover_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
)

func TestModelDiscoverSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var modelDiscoverSpec discover.ModelDiscoverSpec

	assert.Equal(t, discover.DefaultModelDiscoverTimeoutMS, modelDiscoverSpec.EffectiveTimeoutMS())
	assert.Equal(t, discover.DefaultModelDiscoverMaxStdoutBytes, modelDiscoverSpec.EffectiveMaxStdoutBytes())
}

func TestModelDiscoverSpec_DeclaredBoundsWin(t *testing.T) {
	discoverSpec := discover.ModelDiscoverSpec{TimeoutMS: 11, MaxStdoutBytes: 12}

	assert.Equal(t, 11, discoverSpec.EffectiveTimeoutMS())
	assert.Equal(t, 12, discoverSpec.EffectiveMaxStdoutBytes())
}
