package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRevisionRecordCountsAcrossTransactions(t *testing.T) {
	g := newGormRig(t)
	g.set(t, badge(gitOwner, "f1"), `{"n":1}`)
	g.set(t, badge(gitOwner, "f1"), `{"n":2}`)
	g.set(t, badge(gitOwner, "f1"), `{"n":3}`)

	snapshot, err := g.store.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(3), snapshot.Revision)
}
