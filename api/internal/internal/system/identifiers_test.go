package system

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIdentifiers_MintsDistinctIDs(t *testing.T) {
	generator := NewIdentifiers()

	first, second := generator.New(), generator.New()

	assert.NotEmpty(t, first)
	assert.NotEqual(t, first, second)
}
