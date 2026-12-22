package convert_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert/group"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestConvertChat_HarnessRowsKeepTheirOriginAndNoticesFailTheTurn(t *testing.T) {
	res := Convert(t, ledgercorpus.ChatA(), ledgercorpus.Nobody)

	messages := bodies[ledgerprompt.UserMessage](t, res, ledgerrow.KindUserMessage)
	harness := messages[3]
	assert.Equal(t, ledgerprompt.UserMessage{Text: "harness note", Origin: ledgerprompt.OriginHarness}, harness)
	failed := ledgercorpus.RowsOf(res, ledgerrow.KindTurnFailed)
	require.Len(t, failed, 1)
	assert.Equal(t, ledgerturn.Failed{Reason: group.ReasonNotice, Detail: "usage limit reached"}, ledgercorpus.Body[ledgerturn.Failed](t, failed[0]))
	assert.Equal(t, convert.TurnID("chat-a", "h-1"), failed[0].TurnID, "the notice fails the turn it is in")
	last, ok := fold(res).LastTurn()
	require.True(t, ok)
	assert.Equal(t, ledgerturn.StatusFailed, last.Status)
}

func TestConvertChat_AnInferredInterruptionEndsTheTurnThatRecordedNoEnd(t *testing.T) {
	res := Convert(t, ledgercorpus.ChatB(), ledgercorpus.Nobody)

	ends := ledgercorpus.RowsOf(res, ledgerrow.KindTurnEnded)
	require.Len(t, ends, 2)
	assert.Equal(t, convert.TurnID("chat-b", "u-b2"), ends[1].TurnID, "the open reply's id names the runner's turn")
	assert.Equal(t, ledgerturn.Ended{Status: "interrupted", Reason: group.KindInferred, RunnerID: "run-b"}, ledgercorpus.Body[ledgerturn.Ended](t, ends[1]))
	assert.Equal(t, ledgercorpus.At(9, 11, 0), ends[1].At)
}

func TestConvertChat_AnInferredInterruptionOfATurnThatEndedIsRestatedByThatEnd(t *testing.T) {
	in := ledgercorpus.ChatB()
	in.Interruptions[0].TurnID = "msg-b1"

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Empty(t, res.Skipped, "the turn's own end restates it: nothing is left out")
	ends := bodies[ledgerturn.Ended](t, res, ledgerrow.KindTurnEnded)
	assert.Equal(t, ledgerprompt.ReasonDaemonRestart, ends[1].Reason, "the turn with no reply still ends")
}

func TestConvertChat_ATurnBeginsAfterTheOneBeforeItEnds(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Turns[1].EndedAt = ledgercorpus.Ptr(ledgercorpus.At(10, 5, 30))

	res := Convert(t, in, ledgercorpus.Nobody)

	var turnOfRow []string
	for _, r := range res.Rows {
		if slices.Contains([]ledgerrow.Kind{ledgerrow.KindTurnStarted, ledgerrow.KindTurnEnded, ledgerrow.KindTurnFailed}, r.Kind) {
			turnOfRow = append(turnOfRow, r.TurnID)
		}
	}
	for i := 0; i+1 < len(turnOfRow); i += 2 {
		assert.Equal(t, turnOfRow[i], turnOfRow[i+1], "each turn ends before the next starts")
	}
}

func TestConvertChat_ARowOfAnUnknownRoleIsSkipped(t *testing.T) {
	in := ledgercorpus.ChatB()
	in.Turns = append(in.Turns, turn.Turn{ID: "x-1", ChatID: in.ChatID, Role: "system", Seq: 9, DisplayOrder: 9, StartedAt: ledgercorpus.At(9, 20, 0)})

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Contains(t, res.Skipped, `turn x-1: unknown role "system"`)
}

func TestConvertChat_AReplyEndsTheTurnAsItsStatusSays(t *testing.T) {
	for status, want := range map[string]ledgerrow.Kind{
		group.StatusFailed: ledgerrow.KindTurnFailed, group.StatusInterrupted: ledgerrow.KindTurnEnded, group.StatusAbandoned: ledgerrow.KindTurnEnded,
	} {
		in := ledgercorpus.ChatB()
		in.Turns[1].Status = status

		res := Convert(t, in, ledgercorpus.Nobody)

		first := res.Rows[slices.IndexFunc(res.Rows, func(r ledgerrow.Row) bool {
			return r.TurnID == convert.TurnID("chat-b", "u-b1") && (r.Kind == ledgerrow.KindTurnEnded || r.Kind == ledgerrow.KindTurnFailed)
		})]
		assert.Equal(t, want, first.Kind, status)
		if want == ledgerrow.KindTurnEnded {
			assert.Equal(t, ledgerturn.Ended{Status: "interrupted", Reason: status, RunnerID: "run-b"}, ledgercorpus.Body[ledgerturn.Ended](t, first))
		}
	}
}

func TestConvertChat_AReplyWithNoPromptIsATurnAndANoticeOutsideOneAMarker(t *testing.T) {
	in := ledgercorpus.ChatB()
	in.Turns = in.Turns[1:2]
	in.Turns = append([]turn.Turn{{ID: "n-0", ChatID: in.ChatID, Role: convert.RoleNotice, Text: "rate limited", StartedAt: ledgercorpus.At(9, 0, 30)}}, in.Turns...)
	in.Interruptions = nil

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Empty(t, ledgercorpus.RowsOf(res, ledgerrow.KindUserMessage))
	assert.Equal(t, convert.TurnID("chat-b", "msg-b1"), ledgercorpus.RowsOf(res, ledgerrow.KindTurnStarted)[0].TurnID)
	assert.Equal(t, []ledgermarker.Marker{{Kind: ledgermarker.Notification, Detail: "rate limited"}}, bodies[ledgermarker.Marker](t, res, ledgerrow.KindMarker))
}

func TestConvertChat_AReplyWithNoIDIsNamedByItsSeq(t *testing.T) {
	in := ledgercorpus.ChatB()
	in.Turns[1].ID = ""

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Equal(t, "seq-2", bodies[ledgermessage.AssistantText](t, res, ledgerrow.KindAssistantText)[0].MessageID)
}

func TestConvertChat_ANoticeBeforeAnyTurnNamedByAPromptIsAMarker(t *testing.T) {
	in := ledgercorpus.ChatB()
	in.Turns[0].Role = convert.RoleNotice
	in.Prompts = []dialogue.Prompt{{RequestID: in.Turns[0].ID, Text: "hi", State: "uncertain", CreatedAt: ledgercorpus.At(9, 0, 50), UpdatedAt: ledgercorpus.At(9, 0, 55)}}

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Equal(t, []ledgermarker.Marker{{Kind: ledgermarker.Notification, Detail: "hi"}}, bodies[ledgermarker.Marker](t, res, ledgerrow.KindMarker))
	assert.Len(t, ledgercorpus.RowsOf(res, ledgerrow.KindPromptSettled), 1)
}
