package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestDecoded_KeepsThePathAndTheInnerSelector(t *testing.T) {
	branch := descriptor.Decoded(" a ", " b ")

	assert.Equal(t, "a", branch.Source())
	assert.Equal(t, "b", branch.Inner())
}
