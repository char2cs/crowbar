package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestMoveStages_RequestingAMoveRecordsItInTheLedger(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := agent.StagesOf(w.agent).MoveRequest.Request(t.Context(), "t1", runner.Move{RequestID: requestID, To: targetKey, ToDir: targetDir})

	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, ok := state.PendingMove()
	assert.True(t, ok)
	assert.Equal(t, requestID, pending.RequestID)
}
