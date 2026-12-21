package table_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTableRolesShareOneRoster(t *testing.T) {
	tracked := table.NewTable[string]()

	require.NoError(t, tracked.Add(liveRunner("r1", "t1")))
	tracked.MarkStarted("r1")
	claim, claimed := tracked.ClaimExit("r1")

	assert.True(t, claimed)
	assert.True(t, claim.Started)
	_, settled := tracked.Settled("t1")
	assert.False(t, settled)
}
