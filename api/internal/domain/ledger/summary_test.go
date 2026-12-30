package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestSummary_AnIdleChatNamesItsLastTurnItsReplyAndItsFailedMove(t *testing.T) {
	summary := ledger.Fold("c1", sequenced(t,
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{}),
		row(t, ledgerrow.KindTurnEnded, "T1", turn.Ended{Status: string(turn.StatusDone)}),
		row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{}),
		row(t, ledgerrow.KindAssistantText, "T2", ledgermessage.AssistantText{
			MessageID: ledgermessage.ReplyID("T2"), Index: ledgermessage.IndexComplete, Text: "all done",
		}),
		row(t, ledgerrow.KindTurnEnded, "T2", turn.Ended{Status: string(turn.StatusDone)}),
		row(t, ledgerrow.KindMove, "", move.Move{Phase: move.Requested, RequestID: "m1", To: "f1"}),
		row(t, ledgerrow.KindMove, "", move.Move{Phase: move.Failed, RequestID: "m1", Reason: "no room"}),
	)).Summary()

	require.NotNil(t, summary.LastTurn)
	assert.Equal(t, "T2", summary.LastTurn.ID)
	assert.Equal(t, turn.StatusDone, summary.LastTurn.Status)
	assert.Equal(t, "all done", summary.Reply)
	assert.Equal(t, "no room", summary.MoveFailed)
	assert.Nil(t, summary.PendingMove)
	assert.Empty(t, summary.LiveRunnerID)
}

func TestSummary_AWorkingChatNamesItsRunnerAndTheMoveThatWaits(t *testing.T) {
	summary := ledger.Fold("c1", sequenced(t,
		row(t, ledgerrow.KindRunnerStarted, "", runner.Started{RunnerID: "run-1"}),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RunnerID: "run-1"}),
		row(t, ledgerrow.KindMove, "", move.Move{Phase: move.Requested, RequestID: "m1", To: "f1"}),
	)).Summary()

	assert.Equal(t, "run-1", summary.LiveRunnerID)
	require.NotNil(t, summary.PendingMove)
	assert.Equal(t, "f1", summary.PendingMove.To)
	assert.Empty(t, summary.Reply)
}

func TestSummary_AChatAsksUntilItIsAnswered(t *testing.T) {
	asked := ledger.Fold("c1", sequenced(t,
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{}),
		row(t, ledgerrow.KindAsk, "T1", ledgerask.Ask{AskID: "a1", Event: "permission", Kind: "tool_permission", Answerable: true}),
	))
	answered := ledger.Fold("c1", sequenced(t,
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{}),
		row(t, ledgerrow.KindAsk, "T1", ledgerask.Ask{AskID: "a1", Event: "permission", Kind: "tool_permission", Answerable: true}),
		row(t, ledgerrow.KindAskResolved, "T1", ledgerask.Resolved{AskID: "a1"}),
	))

	assert.True(t, asked.Summary().Asking)
	assert.False(t, answered.Summary().Asking)
}

func TestSummary_AnEmptyChatHasNothingToName(t *testing.T) {
	assert.Equal(t, ledger.Summary{}, ledger.State{}.Summary())
}
