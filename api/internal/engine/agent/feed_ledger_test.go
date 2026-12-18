package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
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
	w := newWorld(t)
	feed := agent.NewFeedLedger(w.ledger, w.ledger, fixedWindow{after: 7})
	row, err := ledger.NewRow(ledger.KindMove, "", "", ledger.Move{Phase: ledger.MoveRequested, RequestID: requestID})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", row)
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
