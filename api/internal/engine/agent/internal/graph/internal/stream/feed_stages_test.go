package stream_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/stream"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

type memoryLedger struct {
	rows map[string][]modelledger.Row
}

func newLedger() *memoryLedger {
	return &memoryLedger{rows: map[string][]modelledger.Row{}}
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
	rows, err := decide(modelledger.State{ChatID: chatID})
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
	m.rows[chatID] = append(m.rows[chatID], rows...)
	return rows, modelledger.State{ChatID: chatID}, nil
}

func (m *memoryLedger) State(
	_ context.Context,
	chatID string,
) (
	modelledger.State,
	error,
) {
	return modelledger.State{ChatID: chatID}, nil
}

func (m *memoryLedger) Read(
	_ context.Context,
	chatID string,
	_ int64,
	_ int,
) (
	[]modelledger.Row,
	error,
) {
	return m.rows[chatID], nil
}

func (m *memoryLedger) View(
	_ context.Context,
	chatID string,
	fn func(modelledger.State) error,
) error {
	return fn(modelledger.State{ChatID: chatID})
}

func (m *memoryLedger) Watch(
	_ context.Context,
	chatID string,
) (
	modelledger.State,
	<-chan struct{},
	error,
) {
	return modelledger.State{ChatID: chatID}, nil, nil
}

type noReports struct{}

func (noReports) FindByKey(
	context.Context,
	string,
) (
	*telemetry.ChatTelemetry,
	error,
) {
	return nil, nil
}

func (noReports) Save(
	context.Context,
	telemetry.ChatTelemetry,
) error {
	return nil
}

func (noReports) Delete(
	context.Context,
	string,
) error {
	return nil
}

func (noReports) FindAll(
	context.Context,
) (
	[]telemetry.ChatTelemetry,
	error,
) {
	return nil, nil
}

type noBlobs struct{}

func (noBlobs) Put(
	[]byte,
) (
	string,
	error,
) {
	return "", nil
}

func (noBlobs) Get(
	string,
) (
	[]byte,
	error,
) {
	return nil, nil
}

type rootThread struct{}

func (rootThread) Subtree(
	_ context.Context,
	threadID string,
) (
	[]string,
	error,
) {
	return []string{threadID}, nil
}

func (rootThread) Ancestors(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type plainTexts struct{}

func (plainTexts) Wrapper() string {
	return "%s"
}

func (plainTexts) ResumeWrapper() string {
	return "%s"
}

func (plainTexts) Lineage() string {
	return "%s"
}

type present struct{}

func (present) Present(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return true, nil
}

func TestFeedStages_AThreadWithoutAncestorsHasNoHandoffContext(t *testing.T) {
	ledgers := newLedger()
	var watching late.Late[intake.Watching]
	stages := stream.NewFeedStages(
		t.Context(), noReports{}, ledgers, ledgers, fixedWindow{}, noBlobs{},
		rootThread{}, plainTexts{}, chatlog.NewReadTurns(ledgers), present{}, &watching,
	)

	got, err := stages.Handoff.ThreadContext(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, got)
}
