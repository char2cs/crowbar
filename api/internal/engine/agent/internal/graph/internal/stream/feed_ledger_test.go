package stream_test

import (
	"context"
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/stream"
)

type fixedWindow struct {
	after int64
}

func (f fixedWindow) Window(
	context.Context,
	string,
	modelledger.WindowSpec,
	[]string,
) (
	int64,
	error,
) {
	return f.after, nil
}

func TestFeedLedger_ReadsAndWindowsThroughItsThreePorts(t *testing.T) {
	ledgers := newLedger()
	feed := stream.NewFeedLedger(ledgers, ledgers, fixedWindow{after: 7})
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: "6f1c2f6e-3f0a-4c3e-8d0b-1a2b3c4d5e6f"})
	require.NoError(t, err)
	_, _, err = ledgers.Append(t.Context(), "t1", row)
	require.NoError(t, err)

	page, err := feed.Read(t.Context(), "t1", 0, 10)
	require.NoError(t, err)
	state, err := feed.State(t.Context(), "t1")
	require.NoError(t, err)
	after, err := feed.Window(t.Context(), "t1", modelledger.WindowSpec{}, nil)

	require.NoError(t, err)
	assert.Len(t, page, 1)
	assert.NotNil(t, state)
	assert.Equal(t, int64(7), after)
}
