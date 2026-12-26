package eventstore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnapshotEntry_TableHoldsAggregateVersionAndData(t *testing.T) {
	store := newTestSnapshotStore(t)
	impl, ok := store.(*snapshotStore)
	require.True(t, ok)
	sqlDB, err := impl.db.DB()
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"aggregate_id", "version", "data"}, tableColumns(t, sqlDB, "snapshots"))
}
