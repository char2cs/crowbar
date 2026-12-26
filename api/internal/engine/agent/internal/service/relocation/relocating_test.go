package relocation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRelocating_CancelApplyAndFailReachTheirOwners(t *testing.T) {
	recorded := &moves{}
	relocator := newRelocator(recorded)

	require.NoError(t, relocator.CancelMove(t.Context(), "t1", "withdrawn"))
	require.NoError(t, relocator.ApplyMove(t.Context(), "t1", "req-1", ""))
	require.NoError(t, relocator.FailMove(t.Context(), "t1", "req-1", "boom"))

	assert.Equal(t, []string{"cancel t1", "apply t1", "fail t1"}, recorded.asked)
}
