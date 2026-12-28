package crash

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestStreak_BreaksOnceAndKeepsItsLastReason(t *testing.T) {
	var held streak
	for range ceiling.FailuresInARow - 1 {
		require.False(t, held.fail("first"))
	}
	require.False(t, held.broken())

	require.True(t, held.fail("last"))

	require.True(t, held.broken())
	require.Equal(t, "last", held.reason)
	require.False(t, held.fail("later"))
}
