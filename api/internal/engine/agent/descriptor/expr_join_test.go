package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestJoin_KeepsTheTrimmedPartsInOrder(t *testing.T) {
	branch := descriptor.Join(" a ", "b")

	assert.Equal(t, []string{"a", "b"}, branch.Parts())
}
