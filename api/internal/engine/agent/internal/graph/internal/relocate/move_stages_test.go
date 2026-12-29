package relocate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/relocate"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type memoryLedger struct {
	rows []modelledger.Row
}

func (m *memoryLedger) Do(
	_ context.Context,
	chatID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	rows, err := decide(ledger.Fold(chatID, m.rows))
	m.rows = append(m.rows, rows...)
	return rows, ledger.Fold(chatID, m.rows), err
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
	return rows, ledger.Fold(chatID, m.rows), nil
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

type nothingHanded struct{}

func (nothingHanded) Owed(
	context.Context,
	string,
) bool {
	return false
}

func (nothingHanded) Owes(
	context.Context,
	string,
	modelledger.State,
) bool {
	return false
}

func (nothingHanded) Await(
	context.Context,
	string,
) error {
	return nil
}

type untouched struct{}

func (untouched) Touch(
	context.Context,
	string,
) {
}

func TestMoveStages_RequestingAMoveRecordsItInTheLedger(t *testing.T) {
	history := &memoryLedger{}
	stages := relocate.NewMoveStages(
		history, nil, nil, nil, nil, nil, table.NewTable[runnerexit.Exit](), presence.NewBackground(), nil, nil,
		untouched{}, nil, nil, nil, nil, nil, "", nothingHanded{},
	)

	_, err := stages.Request.Request(t.Context(), "t1", runner.Move{RequestID: "req-1", To: "f2", ToDir: "/space/wt2"})

	require.NoError(t, err)
	state, err := history.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, ok := state.PendingMove()
	assert.True(t, ok)
	assert.Equal(t, "req-1", pending.RequestID)
}
