package lock

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestLockHome_CloseIsIdempotent(t *testing.T) {
	lock, err := Lock(testutil.FixtureHome(t))
	require.NoError(t, err)

	require.NoError(t, lock.Close())
	require.NoError(t, lock.Close())
}
