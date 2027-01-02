package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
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

func queuedPrompt(
	t *testing.T,
	requestID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindPromptQueued, "", queue.Message{RequestID: requestID, Text: requestID})
}

func TestQueueReady_OnlyAQuietThreadHandsOutItsOldestMessage(t *testing.T) {
	began := row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1", RunnerID: "run-1"})
	settled := row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "q1", Reason: prompt.ReasonRetracted})
	tests := []struct {
		name string
		rows []ledgerrow.Row
		want string
	}{
		{name: "at rest", want: "q1"},
		{name: "a turn runs", rows: []ledgerrow.Row{crowbarPrompt(t, "r1", "a", "T1"), began}},
		{name: "the turn ended", rows: []ledgerrow.Row{crowbarPrompt(t, "r1", "a", "T1"), began, row(t, ledgerrow.KindTurnEnded, "T1", turn.Ended{Status: "done"})}, want: "q1"},
		{name: "a prompt is on its way", rows: []ledgerrow.Row{crowbarPrompt(t, "r1", "a", "T1")}},
		{name: "a move waits", rows: []ledgerrow.Row{row(t, ledgerrow.KindMove, "", move.Move{Phase: move.Requested, RequestID: "m1"})}},
		{name: "the chat compacts", rows: []ledgerrow.Row{compaction(t, "")}},
		{name: "the queue is held", rows: []ledgerrow.Row{row(t, ledgerrow.KindQueue, "", queue.Hold{Phase: queue.Held})}},
		{name: "the oldest was sent", rows: []ledgerrow.Row{crowbarPrompt(t, "q1", "a", "T1"), row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "q1", Consumed: true})}, want: "q2"},
		{name: "what went before it failed", rows: []ledgerrow.Row{crowbarPrompt(t, "r1", "a", "T1"), row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "r1", Reason: prompt.ReasonNotStarted})}},
		{name: "what went before it was taken back", rows: []ledgerrow.Row{crowbarPrompt(t, "r1", "a", "T1"), row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "r1", Reason: prompt.ReasonRetracted})}, want: "q1"},
		{name: "the oldest was taken out", rows: []ledgerrow.Row{settled}, want: "q2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := append([]ledgerrow.Row{queuedPrompt(t, "q1"), queuedPrompt(t, "q2")}, tt.rows...)

			next, ready := ledger.Fold("c1", sequenced(t, rows...)).QueueReady()

			assert.Equal(t, tt.want != "", ready)
			assert.Equal(t, tt.want, next.RequestID)
		})
	}
}

func TestQueue_KeepsAChatOpen(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, queuedPrompt(t, "q1")))

	assert.True(t, st.HasOpenWork())
}

type outcomeCase struct {
	name string
	rows []ledgerrow.Row
	want prompt.Outcome
}

func (tc outcomeCase) run(t *testing.T) {
	assert.Equal(t, tc.want, ledger.Fold("c1", sequenced(t, tc.rows...)).Outcome("r1"))
}

func TestStateOutcome(t *testing.T) {
	waiting := row(t, ledgerrow.KindPromptQueued, "", queue.Message{RequestID: "r1", Text: "a"})
	sent := crowbarPrompt(t, "r1", "a", "T1")
	started := row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1", RunnerID: "run-1"})
	settled := func(body prompt.Settled) ledgerrow.Row {
		body.RequestID = "r1"
		return row(t, ledgerrow.KindPromptSettled, "", body)
	}
	tests := []outcomeCase{
		{name: "never heard of", want: prompt.Outcome{State: prompt.FateUnknown}},
		{name: "waits", rows: []ledgerrow.Row{waiting}, want: prompt.Outcome{State: prompt.FateWaiting}},
		{name: "on its way", rows: []ledgerrow.Row{sent}, want: prompt.Outcome{State: prompt.FatePending}},
		{name: "its turn began", rows: []ledgerrow.Row{sent, started}, want: prompt.Outcome{State: prompt.FateDelivered}},
		{
			name: "its turn is over",
			rows: []ledgerrow.Row{sent, started, row(t, ledgerrow.KindTurnEnded, "T1", turn.Ended{Status: string(turn.StatusDone)})},
			want: prompt.Outcome{State: prompt.FateConsumed},
		},
		{
			name: "taken back before it came",
			rows: []ledgerrow.Row{settled(prompt.Settled{Reason: prompt.ReasonRetracted, TakeBack: "tb"})},
			want: prompt.Outcome{State: prompt.FateRetracted, TakeBack: "tb"},
		},
		{
			name: "taken out of the queue",
			rows: []ledgerrow.Row{waiting, settled(prompt.Settled{Reason: prompt.ReasonRetracted, TakeBack: "tb"})},
			want: prompt.Outcome{State: prompt.FateRetracted, TakeBack: "tb"},
		},
		{
			name: "taken back before its turn",
			rows: []ledgerrow.Row{sent, settled(prompt.Settled{Reason: prompt.ReasonRetracted, TakeBack: "tb"})},
			want: prompt.Outcome{State: prompt.FateRetracted, TakeBack: "tb"},
		},
		{
			name: "its turn was taken back",
			rows: []ledgerrow.Row{sent, started, row(t, ledgerrow.KindTurnEnded, "T1", turn.Ended{
				Status: string(turn.StatusInterrupted), Reason: prompt.ReasonRetracted, TakeBack: "tb",
			})},
			want: prompt.Outcome{State: prompt.FateRetracted, TakeBack: "tb"},
		},
		{
			name: "the agent took it",
			rows: []ledgerrow.Row{sent, settled(prompt.Settled{Consumed: true, Reason: prompt.ReasonJoinedTurn})},
			want: prompt.Outcome{State: prompt.FateConsumed},
		},
		{
			name: "it did not get through",
			rows: []ledgerrow.Row{sent, settled(prompt.Settled{Reason: prompt.ReasonDeliveryFailed})},
			want: prompt.Outcome{State: prompt.FateFailed},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
