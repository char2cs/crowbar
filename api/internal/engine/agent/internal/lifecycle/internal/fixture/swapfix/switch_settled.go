package swapfix

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/stretchr/testify/require"
)

func NewHold(
	t *testing.T,
) (
	*lease.Hold,
	context.Context,
) {
	t.Helper()
	holds := lease.NewHolds(lease.NewLocks(), lease.NewParks())
	hold, park, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	t.Cleanup(hold.Release)
	return hold, park
}
