package dropplan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/dropfix"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestDropImpl_CarriesEveryFailedUndismissedOperationAndDropsTheRest(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := dropfix.NewRecordedDrop()

	require.NoError(t, dropfix.RunDrop(t, h, dropfix.DroppedOperations{Rows: dropfix.LegacyOperations()}, written))

	assert.Len(t, written.Operations, 2)
	assert.Equal(t, 1, written.Legacy)
	assert.Equal(t, 1, written.Closed)
	for _, op := range written.Operations {
		assert.Equal(t, operation.Failed, op.State)
		assert.False(t, op.Dismissed)
		assert.NotNil(t, op.Error)
	}
}
