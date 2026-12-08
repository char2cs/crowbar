package migration_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPendingImpl_KeysEveryOperationToItsSourceRow(t *testing.T) {
	first := writePending(t, testutil.FixtureHome(t))
	second := writePending(t, testutil.FixtureHome(t))

	assert.Equal(t, first.operations, second.operations)
	for id := range first.operations {
		_, err := uuid.Parse(id)
		require.NoError(t, err)
	}
}

func TestPendingImpl_LeavesTheOperationsOpenForTheBootResume(t *testing.T) {
	written := writePending(t, testutil.FixtureHome(t))

	for _, op := range written.operations {
		assert.Equal(t, operation.Lapsed, op.State, op.Label)
		assert.True(t, op.State.Retryable(), op.Label)
		assert.False(t, op.Dismissed, op.Label)
		assert.Equal(t, fixedClock{}.Now(), op.CreatedAt, op.Label)
	}
}
