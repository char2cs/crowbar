package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/session"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type memoryLedger struct {
	rows []modelledger.Row
}

func (m *memoryLedger) Do(
	ctx context.Context,
	chatID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	if err := ctx.Err(); err != nil {
		return nil, modelledger.State{}, err
	}
	rows, err := decide(modelledger.State{ChatID: chatID})
	m.rows = append(m.rows, rows...)
	return rows, modelledger.State{ChatID: chatID}, err
}

func (m *memoryLedger) Append(
	_ context.Context,
	chatID string,
	rows ...modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	m.rows = append(m.rows, rows...)
	return rows, modelledger.State{ChatID: chatID}, nil
}

func (m *memoryLedger) State(
	_ context.Context,
	chatID string,
) (
	modelledger.State,
	error,
) {
	return ledger.Fold(chatID, m.rows), nil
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

func TestResumeSettler_SettleAppliesTheDecisionToTheThreadsLedgerEvenWhenCancelled(t *testing.T) {
	history := &memoryLedger{}
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: "req-1"})
	require.NoError(t, err)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	session.NewResumeSettler(history).Settle(cancelled, "t1", decided{row}.decide)

	state, err := history.State(t.Context(), "t1")
	require.NoError(t, err)
	_, pending := state.PendingMove()
	assert.True(t, pending)
}
