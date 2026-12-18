package persisted_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist/persisttest"
)

func TestRevisionRecordCountsAcrossTransactions(t *testing.T) {
	g := persisttest.NewGormRig(t)
	g.Set(t, persisttest.Badge(decorationtest.GitOwner, "f1"), `{"n":1}`)
	g.Set(t, persisttest.Badge(decorationtest.GitOwner, "f1"), `{"n":2}`)
	g.Set(t, persisttest.Badge(decorationtest.GitOwner, "f1"), `{"n":3}`)

	snapshot, err := g.Store.Snapshot(context.Background(), decorationtest.SpaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(3), snapshot.Revision)
}
