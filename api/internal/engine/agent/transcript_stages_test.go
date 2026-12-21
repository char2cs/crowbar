package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTranscriptStages_PayloadsStoreToolInputAndResultInTheBlobs(t *testing.T) {
	w := newWorld(t)

	refs := agent.StagesOf(w.agent).Payloads.Put(t.Context(), &tool.Event{Input: []byte("in"), Result: []byte("out")})

	input, err := w.blobs.Get(refs.Input)
	require.NoError(t, err)
	result, err := w.blobs.Get(refs.Result)
	require.NoError(t, err)
	assert.Equal(t, "in", string(input))
	assert.Equal(t, "out", string(result))
}

func TestTranscriptStages_WriterAppendsTheDecidedRowsUnderTheThreadsLock(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: requestID})
	require.NoError(t, err)

	rows, err := stages.Writer.Do(t.Context(), "c1", decided{row}.decide)

	require.NoError(t, err)
	assert.Len(t, rows, 1)
	unlock, err := stages.Live.Locks.Lock(t.Context(), "c1")
	require.NoError(t, err)
	unlock()
}

func TestTranscriptStages_TurnsReadTheLedgerOfAThread(t *testing.T) {
	w := newWorld(t)

	turns, err := agent.StagesOf(w.agent).Turns.Turns(t.Context(), "c1")

	require.NoError(t, err)
	assert.Empty(t, turns)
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
