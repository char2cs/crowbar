package due_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMovingWaiting_AMoveThatIsNotParkedIsNotWaiting(t *testing.T) {
	moves, ledger := newMoves()
	ledger.requestPreparedMove(t, "t1")

	waiting, err := moves.Waiting(t.Context(), "s1", "f2")

	require.NoError(t, err)
	assert.Empty(t, waiting)
}
