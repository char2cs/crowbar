package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIDGenerator_MintsDistinctIDs(t *testing.T) {
	generator := newIDGenerator()

	first, second := generator.New(), generator.New()

	assert.NotEmpty(t, first)
	assert.NotEqual(t, first, second)
}
