package update_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_WithNothingInstalledThereIsNothingToRecover(t *testing.T) {
	given := newWorld(t)
	_, recovery := given.build()

	require.NoError(t, recovery.Recover(t.Context(), nil))

	assert.Empty(t, given.steps)
}
