package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestDropImpl_CarriesEveryFailedUndismissedOperationAndDropsTheRest(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := newRecordedDrop()

	require.NoError(t, runDrop(t, h, droppedOperations{rows: legacyOperations()}, written))

	assert.Len(t, written.operations, 2)
	assert.Equal(t, 1, written.legacy)
	assert.Equal(t, 1, written.closed)
	for _, op := range written.operations {
		assert.Equal(t, operation.Failed, op.State)
		assert.False(t, op.Dismissed)
		assert.NotNil(t, op.Error)
	}
}
