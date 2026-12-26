package snapshot_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"

	"github.com/stretchr/testify/require"
)

func TestRecord_PendingUntilItHasAPhase(t *testing.T) {
	require.True(t, snapshot.Record{}.Pending())
	require.False(t, snapshot.Record{Phase: "running"}.Pending())
}

func TestRecord_MovingWhileAMoveIsPending(t *testing.T) {
	require.False(t, snapshot.Record{}.Moving())
	require.True(t, snapshot.Record{PendingMove: []byte(`{}`)}.Moving())
}
