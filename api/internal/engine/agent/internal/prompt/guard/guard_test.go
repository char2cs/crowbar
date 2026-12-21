package guard_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_RolesShareTheLedger(t *testing.T) {
	guarded := newGuard(newLedger())

	require.NoError(t, guarded.RequireIdle(t.Context(), threadID, runnerID))
	require.NoError(t, guarded.RequireNoPending(t.Context(), threadID))
	_, done, err := guarded.Replay(t.Context(), threadID, requestID, "hello")

	require.NoError(t, err)
	assert.False(t, done)
}
