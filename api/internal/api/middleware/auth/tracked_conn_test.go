package auth_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
)

func TestTrackedConn_CloseTwiceDoesNotPanicAndStaysClosed(t *testing.T) {
	t.Parallel()
	held, peer := hijackAs(t, auth.NewConns())

	require.NoError(t, held.Close())
	require.NoError(t, held.Close())

	assertClosedByPeer(t, peer)
}
