package agent_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestResumeSettler_SettleAppliesTheDecisionToTheThreadsLedgerEvenWhenCancelled(t *testing.T) {
	w := newWorld(t)
	settler := agent.NewResumeSettler(w.ledger)
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: requestID})
	require.NoError(t, err)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	settler.Settle(cancelled, "t1", decided{row}.decide)

	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, pending := state.PendingMove()
	assert.True(t, pending)
}

type decided []modelledger.Row

func (d decided) decide(
	modelledger.State,
) (
	[]modelledger.Row,
	error,
) {
	return d, nil
}
