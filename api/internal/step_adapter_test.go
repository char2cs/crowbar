package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenAdapter_BuildsTheStores(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.adapters)
}

func TestCommitHookOptions(t *testing.T) {
	assert.Empty(t, commitHookOptions(nil))
	assert.Len(t, commitHookOptions(func(string) {}), 1)
}
