package agent_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestLedgerSubscriber_TheThreadWorksFromATurnStartUntilItEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := ledger.NewRow(ledger.KindTurnEnded, "T-1", "", ledger.TurnEnded{Status: string(ledger.TurnStatusDone)})
	require.NoError(t, err)
	assert.False(t, w.agent.Threads().IsWorking("t1"))

	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	assert.True(t, w.agent.Threads().IsWorking("t1"))
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.False(t, w.agent.Threads().IsWorking("t1"))
}

func TestLedgerSubscriber_AWorkingThreadIsNotDeletedWhileItsSubtreeWorks(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)

	_, err = w.agent.Threads().Delete(t.Context(), "t1")

	require.Error(t, err)
	_, getErr := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, getErr)
}

func TestLedgerSubscriber_ATurnStartAndEndEachAnnounceTheThreadChanged(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := ledger.NewRow(ledger.KindTurnEnded, "T-1", "", ledger.TurnEnded{Status: string(ledger.TurnStatusDone)})
	require.NoError(t, err)

	before := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	afterStart := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, []event.Name{event.ThreadChanged}, afterStart[len(before):])
	assert.Equal(t, []event.Name{event.ThreadChanged, event.ThreadChanged}, w.announced(t, "t1")[len(before):])
}

func TestLedgerSubscriber_AMoveRequestedMidTurnAppliesWhenTheTurnEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := ledger.NewRow(ledger.KindTurnEnded, "T-1", "", ledger.TurnEnded{Status: string(ledger.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	w.requestMove(t, "t1")

	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		state, stateErr := w.ledger.State(t.Context(), "t1")
		require.NoError(t, stateErr)
		_, pending := state.PendingMove()
		return !pending
	}, 5*time.Second, 10*time.Millisecond)
	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, targetDir, got.Cwd)
}
