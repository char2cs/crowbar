package runner_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/runner"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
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

type nothingOpen struct{ ledgerport.Sweep }

func (nothingOpen) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

type untouched struct{}

func (untouched) Touch(
	context.Context,
	string,
) {
}

type noEndings struct{}

func (noEndings) MarkEnding(
	model.Runner,
	string,
) (
	<-chan struct{},
	bool,
) {
	return nil, false
}

func (noEndings) EndMarked(
	context.Context,
	model.Runner,
) error {
	return nil
}

func (noEndings) Retire(
	context.Context,
	model.Runner,
	string,
) (
	<-chan struct{},
	error,
) {
	return nil, nil
}

func TestStopStages_StoppingAThreadWithNothingLiveSucceeds(t *testing.T) {
	locks := exclusion.NewLocks()
	stages := runner.NewStopStages(
		&memoryLedger{}, nothingOpen{}, table.NewTable[runnerexit.Exit](),
		registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), nil, nil, nil, nil, noEndings{}, nil,
		exclusion.NewParks(), locks, progress.NewPhases(untouched{}), untouched{},
	)

	err := stages.Thread.Stop(t.Context(), "t1")

	require.NoError(t, err)
}

type recordedEndings struct {
	noEndings
	causes chan string
}

func (r recordedEndings) MarkEnding(
	_ model.Runner,
	cause string,
) (
	<-chan struct{},
	bool,
) {
	r.causes <- cause
	return nil, true
}

func TestStopStages_HaltRecordsItsCauseAndEndsTheProgram(t *testing.T) {
	working := func(t *testing.T) []modelledger.Row {
		t.Helper()
		row, err := modelledger.NewRow(modelledger.KindTurnStarted, "T1", "", turn.Started{RunnerID: "r1"})
		require.NoError(t, err)
		return []modelledger.Row{row}
	}
	tests := []struct {
		name  string
		live  []model.Runner
		cause string
		ended []string
	}{
		{name: "with its program running", live: []model.Runner{{ID: "r1", CurrentChatID: "t1"}}, cause: turn.ReasonTimedOut, ended: []string{"stopped"}},
		{name: "with no program left", cause: turn.ReasonExtensionOff},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			history := &memoryLedger{rows: working(t)}
			endings := recordedEndings{causes: make(chan string, 1)}
			stages := stopStages(t, history, endings, tc.live)

			err := stages.Halt(t.Context(), "t1", tc.cause)

			require.NoError(t, err)
			last, ok := ledger.Fold("t1", history.rows).LastTurn()
			require.True(t, ok)
			assert.Equal(t, tc.cause, last.Reason)
			assert.Equal(t, tc.ended, drained(endings.causes))
		})
	}
}

func stopStages(
	t *testing.T,
	history *memoryLedger,
	endings recordedEndings,
	live []model.Runner,
) runner.StopStages {
	t.Helper()
	running := table.NewTable[runnerexit.Exit]()
	for _, member := range live {
		require.NoError(t, running.Add(member))
	}
	return runner.NewStopStages(
		history, nothingOpen{}, running,
		registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), nil, nil, nil, noDiff, endings, nil,
		exclusion.NewParks(), exclusion.NewLocks(), progress.NewPhases(untouched{}), untouched{},
	)
}

func noDiff(
	string,
	string,
) string {
	return ""
}

func drained(
	ch chan string,
) (got []string) {
	for len(ch) > 0 {
		got = append(got, <-ch)
	}
	return got
}
