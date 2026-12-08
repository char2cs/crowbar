package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestPaths_KeepsTheOrderOfTheTrimmedBranches(t *testing.T) {
	paths := descriptor.Paths(" first ", "second")

	assert.Equal(t, descriptor.Expr{descriptor.Path("first"), descriptor.Path("second")}, paths)
	assert.Equal(t, "first", paths.Literal())
}
