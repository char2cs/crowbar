package inspect_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew_TheSurfaceAndTheStandingReadOneRegistry(t *testing.T) {
	surface, standing := newInspected(t, newWorld(t))

	entry, enabled := standing.Find(demoID)

	assert.False(t, enabled)
	assert.Zero(t, entry)
	assert.Empty(t, surface.Installed())
	assert.Empty(t, surface.Contributions().Entries)
}
