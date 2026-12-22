package substrate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/substrate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
)

type fakeBlobs map[string][]byte

func (b fakeBlobs) Put(
	data []byte,
) (
	string,
	error,
) {
	ref := string(data)
	b[ref] = data
	return ref, nil
}

func (b fakeBlobs) Get(
	ref string,
) (
	[]byte,
	error,
) {
	return b[ref], nil
}

type fakeLedger struct{}

func (fakeLedger) Do(
	_ context.Context,
	chatID string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	rows, err := decide(ledger.State{ChatID: chatID})
	return rows, ledger.State{ChatID: chatID}, err
}

func (fakeLedger) Append(
	_ context.Context,
	chatID string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	return rows, ledger.State{ChatID: chatID}, nil
}

func (fakeLedger) State(
	_ context.Context,
	chatID string,
) (
	ledger.State,
	error,
) {
	return ledger.State{ChatID: chatID}, nil
}

func (fakeLedger) Read(
	context.Context,
	string,
	int64,
	int,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

func (fakeLedger) View(
	_ context.Context,
	chatID string,
	fn func(ledger.State) error,
) error {
	return fn(ledger.State{ChatID: chatID})
}

func (fakeLedger) Watch(
	_ context.Context,
	chatID string,
) (
	ledger.State,
	<-chan struct{},
	error,
) {
	return ledger.State{ChatID: chatID}, nil, nil
}

type decided []ledger.Row

func (d decided) decide(
	ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return d, nil
}

func TestTranscriptStages_PayloadsStoreToolInputAndResultInTheBlobs(t *testing.T) {
	blobs := fakeBlobs{}
	stages := substrate.NewTranscriptStages(fakeLedger{}, fakeLedger{}, blobs, exclusion.NewLocks())

	refs := stages.Payloads.Put(t.Context(), &tool.Event{Input: []byte("in"), Result: []byte("out")})

	input, err := blobs.Get(refs.Input)
	require.NoError(t, err)
	result, err := blobs.Get(refs.Result)
	require.NoError(t, err)
	assert.Equal(t, "in", string(input))
	assert.Equal(t, "out", string(result))
}

func TestTranscriptStages_WriterAppendsTheDecidedRowsUnderTheThreadsLock(t *testing.T) {
	locks := exclusion.NewLocks()
	stages := substrate.NewTranscriptStages(fakeLedger{}, fakeLedger{}, fakeBlobs{}, locks)
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: "6f1c2f6e-3f0a-4c3e-8d0b-1a2b3c4d5e6f"})
	require.NoError(t, err)

	rows, err := stages.Writer.Do(t.Context(), "c1", decided{row}.decide)

	require.NoError(t, err)
	assert.Len(t, rows, 1)
	unlock, err := locks.Lock(t.Context(), "c1")
	require.NoError(t, err)
	unlock()
}

func TestTranscriptStages_TurnsReadTheLedgerOfAThread(t *testing.T) {
	stages := substrate.NewTranscriptStages(fakeLedger{}, fakeLedger{}, fakeBlobs{}, exclusion.NewLocks())

	turns, err := stages.Turns.Turns(t.Context(), "c1")

	require.NoError(t, err)
	assert.Empty(t, turns)
}
