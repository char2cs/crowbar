package snapshot_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

func TestFactsOfReadsConversationsBusyAndTheLastExit(t *testing.T) {
	st := BoundTo(t, [2]string{"p1", "S1"}, [2]string{"p2", "X1"})
	Appended(t, &st, ledger.KindRunnerStarted, runner.Started{RunnerID: "r1", Provider: "p1"})

	live := snapshot.FactsOf(st)

	assert.Len(t, live.Conversations, 2)
	assert.Equal(t, "X1", live.Current["p2"].SessionID)
	assert.Nil(t, live.LastExit, "a live runner has no exit")

	Appended(t, &st, ledger.KindRunnerExited, runner.Exited{RunnerID: "r1", Reason: "stopped"})
	exited := snapshot.FactsOf(st)

	require.NotNil(t, exited.LastExit)
	assert.Equal(t, "r1", exited.LastExit.RunnerID)
	assert.False(t, exited.Busy)
}

func TestFactsOfKnowsAThreadThatAsks(t *testing.T) {
	st := ledger.State{ChatID: "t1"}
	quiet := snapshot.FactsOf(st)

	Appended(t, &st, ledger.KindTurnStarted, session.TurnStarted{})
	Appended(t, &st, ledger.KindAsk, session.Ask{AskID: "a1", Event: "permission", Kind: "tool_permission", Answerable: true})
	asking := snapshot.FactsOf(st)

	assert.False(t, quiet.Asking)
	assert.True(t, asking.Asking)
	assert.True(t, asking.DiffersFrom(snapshot.LedgerFacts{Busy: asking.Busy}))
}

func TestFactsOfEmptyLedgerHasNoFacts(t *testing.T) {
	facts := snapshot.FactsOf(ledger.State{ChatID: "t1"})

	assert.Empty(t, facts.Conversations)
	assert.Nil(t, facts.PendingMove)
	assert.Nil(t, facts.LastExit)
}

func Appended(
	t *testing.T,
	st *ledger.State,
	kind ledger.Kind,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, "", "", body)
	require.NoError(t, err)
	row.Seq, row.At = st.Head()+1, epochTime()
	st.Apply(row)
}

func epochTime() time.Time { return time.Unix(testEpoch, 0).UTC() }

func BoundTo(
	t *testing.T,
	sessions ...[2]string,
) (
	st ledger.State,
) {
	t.Helper()
	st = ledger.State{ChatID: "t1"}
	for i, ps := range sessions {
		row, err := session.Assign(st, ps[0], ps[1])
		require.NoError(t, err)
		row.Seq, row.At = int64(i+1), epochTime()
		st.Apply(row)
	}
	return st
}

const testEpoch = 1_000
