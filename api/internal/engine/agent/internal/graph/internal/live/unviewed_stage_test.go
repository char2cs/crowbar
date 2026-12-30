package live_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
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

type oneRecord struct{ record record.Record }

func (o oneRecord) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return o.record, nil
}

type stillQuiet struct{}

func (stillQuiet) Of(
	context.Context,
	string,
) (
	quiet.Verdict,
	error,
) {
	return quiet.Verdict{State: background.StateQuiet}, nil
}

func TestUnviewedStage_OnlyAChatInTheBackgroundEndsWithoutHavingBeenOpened(t *testing.T) {
	tests := []struct {
		name   string
		record record.Record
		ended  int
	}{
		{name: "a chat in the background", record: record.Record{CreatedBy: "tracker", Background: true}, ended: 1},
		{name: "a thread an extension started for somebody", record: record.Record{CreatedBy: "tracker"}},
		{name: "a person's chat"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Len(t, endedUnopened(t, tc.record), tc.ended)
		})
	}
}

func endedUnopened(
	t *testing.T,
	held record.Record,
) chan string {
	t.Helper()
	running := live.NewLive(untouched{})
	running.Background = inline{}
	require.NoError(t, running.Table.Add(model.Runner{ID: "r1", CurrentChatID: "t1"}))
	ender := endedRunners{ids: make(chan string, 1)}
	end := live.NewUnviewedEnd(idleLedger{}, running, ender, nothingOwed, oneRecord{record: held}, stillQuiet{})

	end.Changed("t1", ledger.Fold("t1", nil))

	return ender.ids
}

type inline struct{}

func (inline) Run(
	ctx context.Context,
	work func(context.Context),
) {
	work(ctx)
}

func (inline) Stop() {}
