package live_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type idleLedger struct{}

func (idleLedger) Do(
	_ context.Context,
	chatID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	rows, err := decide(ledger.Fold(chatID, nil))
	return rows, ledger.Fold(chatID, rows), err
}

func (idleLedger) Append(
	_ context.Context,
	chatID string,
	rows ...modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	return rows, ledger.Fold(chatID, rows), nil
}

func (idleLedger) State(
	_ context.Context,
	chatID string,
) (
	modelledger.State,
	error,
) {
	return ledger.Fold(chatID, nil), nil
}

type endedRunners struct {
	ids chan string
}

func (e endedRunners) MarkEnding(
	runner model.Runner,
	_ string,
) (
	<-chan struct{},
	bool,
) {
	e.ids <- runner.ID
	return nil, false
}

func (endedRunners) EndMarked(
	context.Context,
	model.Runner,
) error {
	return nil
}

func nothingOwed(
	context.Context,
	string,
) error {
	return nil
}

func TestUnviewedStage_UnviewedThreadAtRestHasItsRunnerEnded(t *testing.T) {
	running := live.NewLive(untouched{})
	require.NoError(t, running.Table.Add(model.Runner{
		ID: "r1", ProviderID: "claude", TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: setting.PermissionLevels()[2],
	}))
	ender := endedRunners{ids: make(chan string, 1)}

	live.NewUnviewedEnd(idleLedger{}, running, ender, nothingOwed, noRecords{}, nil).Unviewed(t.Context(), "t1")

	assert.Equal(t, "r1", <-ender.ids)
	running.Background.Stop()
}

type noRecords struct{}

func (noRecords) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return record.Record{}, record.ErrNotFound
}
