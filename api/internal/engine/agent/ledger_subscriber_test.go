package agent_test

import (
	"testing"
	"time"

	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestLedgerSubscriber_TheThreadWorksFromATurnStartUntilItEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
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
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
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
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)

	before := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	afterStart := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, []event.Name{event.ThreadChanged}, afterStart[len(before):])
	assert.Equal(t, []event.Name{event.ThreadChanged, event.ThreadChanged}, w.announced(t, "t1")[len(before):])
	var blank int
	require.NoError(t, w.db.QueryRowContext(t.Context(), "SELECT count(*) FROM fake_outbox WHERE target = ? AND name = ? AND (id IS NULL OR id = '')", "t1", event.ThreadChanged).Scan(&blank))
	assert.Zero(t, blank, "every announced change carries the id a subscriber keys its delivery by")
}

func TestLedgerSubscriber_AMoveRequestedWhileTheThreadWorksAppliesWhenTheTurnEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	w.requestMove(t, "t1")

	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		got, getErr := w.agent.Threads().Get(t.Context(), "t1")
		return getErr == nil && got.Cwd == targetDir
	}, 5*time.Second, 10*time.Millisecond)
}

func TestLedgerSubscriber_AnAnnouncedChangeAlreadyShowsTheNewWorkingState(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	var seen []bool
	hook := func(fact event.Fact) {
		if fact.Name == event.ThreadChanged {
			seen = append(seen, w.agent.Threads().IsWorking("t1"))
		}
	}
	w.onEmit.Store(&hook)

	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, []bool{true, false}, seen)
}
