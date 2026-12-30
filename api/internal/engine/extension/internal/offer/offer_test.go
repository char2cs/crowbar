package offer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_NothingStagedMeansNothingWaits(t *testing.T) {
	reader, reviewer := newWorld(t).build()

	_, found, err := reviewer.Waiting(t.Context(), demoID)
	require.NoError(t, err)
	_, _, stagedErr := reader.Staged(t.Context(), demoID)

	assert.False(t, found)
	require.Error(t, stagedErr)
}
