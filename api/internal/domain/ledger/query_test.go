package ledger_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestMove_ARequestWaitsForTheRunningTurnToEnd(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1", RunnerID: "run-1"}),
		moveRow(t, move.Move{Phase: move.Requested, RequestID: "m1", To: "ws-b", Label: "b2"}),
	))
	pending, ok := st.PendingMove()
	require.True(t, ok)
	assert.Equal(t, "ws-b", pending.To)
	_, ready := st.MoveReady()
	assert.False(t, ready, "a move never runs over a running turn")
	assert.True(t, st.HasOpenWork(), "a pending move is work the boot pass must see")

	st.Apply(withSeq(row(t, ledgerrow.KindTurnEnded, "T1", turn.Ended{Status: "done"}), 5))
	got, ready := st.MoveReady()
	require.True(t, ready)
	assert.Equal(t, "m1", got.RequestID)
}

func TestMove_ApplyingKeepsTheRequestPendingUntilItEnds(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		moveRow(t, move.Move{Phase: move.Requested, RequestID: "m1", To: "ws-b"}),
		moveRow(t, move.Move{Phase: move.Applying, RequestID: "m1", To: "ws-b"}),
	))
	pending, ok := st.PendingMove()
	require.True(t, ok)
	assert.Equal(t, move.Applying, pending.Phase)
	_, ready := st.MoveReady()
	assert.True(t, ready, "a crash after applying is repaired by applying again")

	st.Apply(withSeq(moveRow(t, move.Move{Phase: move.Done, RequestID: "m1", To: "ws-b", ToDir: "/b"}), 3))
	_, ok = st.PendingMove()
	assert.False(t, ok)
	assert.Equal(t, "/b", st.MovedTo())
}

func TestState_KeepsWhatARetriedChunkIsRecognisedBy(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		text(t, "T1", "m", 0, "A"),
		complete(t, "T1", ledgermessage.ReplyID("T1"), "R"),
		lateText(t, "late", ledgermessage.ReplyID("T1"), 0, "R"),
	))

	found, ok := st.MessageTurn("", "m")
	require.True(t, ok)
	assert.Equal(t, "T1", found)
	assert.True(t, st.HasChunk("", "m", 0))
	assert.False(t, st.HasChunk("", "m", 1))
	last, ok := st.LastMessage("T1")
	require.True(t, ok)
	assert.Equal(t, "late", last)
	id, reply, ok := st.Reply("T1")
	require.True(t, ok)
	assert.Equal(t, ledgermessage.ReplyID("T1"), id)
	assert.Equal(t, "R", reply)
	assert.Equal(t, "R", st.WholeText("", id))
	assert.Empty(t, st.WholeText("", "m"), "a message with no complete row holds no whole text")
}

func TestState_ReplyBeforeNamesThePreviousTurnsReplyOfTheSameRunner(t *testing.T) {
	reply := ledgermessage.ReplyID("T1")
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", reply, "SAID"), ended(t, "T1"),
		turnStart(t, "T2"),
	))

	prev, said, ok := st.ReplyBefore("T2")
	require.True(t, ok)
	assert.Equal(t, "T1", prev)
	assert.Equal(t, "SAID", said)

	_, _, ok = st.ReplyBefore("T1")
	assert.False(t, ok, "the first turn has no turn before it")

	st.Apply(withSeq(text(t, "T2", "m", 0, "spoke"), 9))
	_, _, ok = st.ReplyBefore("T2")
	assert.False(t, ok, "a turn that spoke needs no earlier reply")
}

func TestState_PromptedByAsksThePromptBook(t *testing.T) {
	message, err := ledgerrow.NewRow(ledgerrow.KindUserMessage, "T1", "", prompt.UserMessage{
		RequestID: "r1", Text: "hi", Origin: prompt.OriginCrowbar,
	})
	require.NoError(t, err)

	st := ledger.Fold("chat", []ledgerrow.Row{message})

	assert.True(t, st.PromptedBy(background.AuthorPerson))
	assert.False(t, st.PromptedBy(background.AuthorAgent))
}
