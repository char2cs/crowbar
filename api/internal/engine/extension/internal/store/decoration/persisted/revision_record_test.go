package persisted_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRevisionRecordCountsAcrossTransactions(t *testing.T) {
	g := NewGormRig(t)
	g.Set(t, Badge(GitOwner, "f1"), `{"n":1}`)
	g.Set(t, Badge(GitOwner, "f1"), `{"n":2}`)
	g.Set(t, Badge(GitOwner, "f1"), `{"n":3}`)

	snapshot, err := g.Store.Snapshot(context.Background(), SpaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(3), snapshot.Revision)
}
