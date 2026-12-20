package state_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

func TestFactsOfReadsConversationsBusyAndTheLastExit(t *testing.T) {
	st := threadfix.BoundTo(t, [2]string{"p1", "S1"}, [2]string{"p2", "X1"})
	threadfix.Appended(t, &st, ledger.KindRunnerStarted, runner.RunnerStarted{RunnerID: "r1", Provider: "p1"})

	live := state.FactsOf(st)

	assert.Len(t, live.Conversations, 2)
	assert.Equal(t, "X1", live.Current["p2"].SessionID)
	assert.Nil(t, live.LastExit, "a live runner has no exit")

	threadfix.Appended(t, &st, ledger.KindRunnerExited, runner.RunnerExited{RunnerID: "r1", Reason: "stopped"})
	exited := state.FactsOf(st)

	require.NotNil(t, exited.LastExit)
	assert.Equal(t, "r1", exited.LastExit.RunnerID)
	assert.False(t, exited.Busy)
}

func TestFactsOfEmptyLedgerHasNoFacts(t *testing.T) {
	facts := state.FactsOf(ledger.State{ChatID: "t1"})

	assert.Empty(t, facts.Conversations)
	assert.Nil(t, facts.PendingMove)
	assert.Nil(t, facts.LastExit)
}
