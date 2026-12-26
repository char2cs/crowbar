package threadcorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"
)

func TestRecordedMoves_RefusesAThreadOnce(t *testing.T) {
	recorded := threadcorpus.NewRecordedMoves()
	recorded.FailAt = "t"

	require.ErrorIs(t, recorded.Move(t.Context(), "t", "f"), threadcorpus.ErrMoveRefused)
	require.NoError(t, recorded.Move(t.Context(), "t", "f"))

	assert.Equal(t, []string{"t"}, recorded.Calls)
}
