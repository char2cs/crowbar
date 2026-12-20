package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenAdapter_BuildsTheStores(
	t *testing.T,
	built builtStack,
) {
	assert.NotNil(t, built.Adapters)
}

func TestCommitHookOptions(t *testing.T) {
	assert.Empty(t, commitHookOptions(nil))
	assert.Len(t, commitHookOptions(func(string) {}), 1)
}
