package pendingplan_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/pendingfix"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPendingImpl_KeysEveryOperationToItsSourceRow(t *testing.T) {
	first := pendingfix.WritePending(t, testutil.FixtureHome(t))
	second := pendingfix.WritePending(t, testutil.FixtureHome(t))

	assert.Equal(t, first.Operations, second.Operations)
	for id := range first.Operations {
		_, err := uuid.Parse(id)
		require.NoError(t, err)
	}
}

func TestPendingImpl_LeavesTheOperationsOpenForTheBootResume(t *testing.T) {
	written := pendingfix.WritePending(t, testutil.FixtureHome(t))

	for _, op := range written.Operations {
		assert.Equal(t, operation.Lapsed, op.State, op.Label)
		assert.True(t, op.State.Retryable(), op.Label)
		assert.False(t, op.Dismissed, op.Label)
		assert.Equal(t, pendingfix.FixedClock{}.Now(), op.CreatedAt, op.Label)
	}
}
