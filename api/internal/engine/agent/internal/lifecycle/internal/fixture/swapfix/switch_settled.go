package swapfix

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func NewHold(
	t *testing.T,
) (
	*thread.LiveHold,
	context.Context,
) {
	t.Helper()
	holds := thread.NewLiveHolds(thread.NewLiveLocks(), thread.NewLiveParks())
	hold, park, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	t.Cleanup(hold.Release)
	return hold, park
}
