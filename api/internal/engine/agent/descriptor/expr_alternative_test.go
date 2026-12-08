package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestPath_TrimsAndKeepsOnlyItsSource(t *testing.T) {
	branch := descriptor.Path(" a.b ")

	assert.Equal(t, "a.b", branch.Source())
	assert.Nil(t, branch.Parts())
	assert.Empty(t, branch.Inner())
}
