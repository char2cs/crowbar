package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestLedgerSubscriber_ReportsTheThreadWorkingWhenATurnStartsAndStops(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := ledger.NewRow(ledger.KindTurnEnded, "T-1", "", ledger.TurnEnded{Status: string(ledger.TurnStatusDone)})
	require.NoError(t, err)

	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	assert.Equal(t, agent.WorkingChange{SpaceID: spaceID, ThreadID: "t1", Working: true}, <-w.working)
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, agent.WorkingChange{SpaceID: spaceID, ThreadID: "t1", Working: false}, <-w.working)
}
