package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func appended(
	t *testing.T,
	st *transcript.AliasLedgerState,
	kind ledger.Kind,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, "", "", body)
	require.NoError(t, err)
	row.Seq, row.At = st.Head()+1, testTime()
	st.Apply(row)
}

func TestFactsOfReadsConversationsBusyAndTheLastExit(t *testing.T) {
	st := boundTo(t, [2]string{"p1", "S1"}, [2]string{"p2", "X1"})
	appended(t, &st, ledger.KindRunnerStarted, ledger.RunnerStarted{RunnerID: "r1", Provider: "p1"})

	live := snapshot.FactsOf(st)

	assert.Len(t, live.Conversations, 2)
	assert.Equal(t, "X1", live.Current["p2"].SessionID)
	assert.Nil(t, live.LastExit, "a live runner has no exit")

	appended(t, &st, ledger.KindRunnerExited, ledger.RunnerExited{RunnerID: "r1", Reason: "stopped"})
	exited := snapshot.FactsOf(st)

	require.NotNil(t, exited.LastExit)
	assert.Equal(t, "r1", exited.LastExit.RunnerID)
	assert.False(t, exited.Busy)
}

func TestFactsOfEmptyLedgerHasNoFacts(t *testing.T) {
	facts := snapshot.FactsOf(transcript.AliasLedgerState{ChatID: "t1"})

	assert.Empty(t, facts.Conversations)
	assert.Nil(t, facts.PendingMove)
	assert.Nil(t, facts.LastExit)
}
