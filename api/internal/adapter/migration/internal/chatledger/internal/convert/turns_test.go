package convert_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestConvertChat_HarnessRowsKeepTheirOriginAndNoticesFailTheTurn(t *testing.T) {
	res := fixture.Convert(t, fixture.ChatA(), fixture.Nobody)

	messages := bodies[ledger.UserMessage](t, res, ledger.KindUserMessage)
	harness := messages[3]
	assert.Equal(t, ledger.UserMessage{Text: "harness note", Origin: ledger.OriginHarness}, harness)
	failed := fixture.RowsOf(res, ledger.KindTurnFailed)
	require.Len(t, failed, 1)
	assert.Equal(t, ledger.TurnFailed{Reason: group.ReasonNotice, Detail: "usage limit reached"}, fixture.Body[ledger.TurnFailed](t, failed[0]))
	assert.Equal(t, convert.TurnID("chat-a", "h-1"), failed[0].TurnID, "the notice fails the turn it is in")
	last, ok := fold(res).LastTurn()
	require.True(t, ok)
	assert.Equal(t, ledger.TurnStatusFailed, last.Status)
}

func TestConvertChat_AnInferredInterruptionEndsTheTurnThatRecordedNoEnd(t *testing.T) {
	res := fixture.Convert(t, fixture.ChatB(), fixture.Nobody)

	ends := fixture.RowsOf(res, ledger.KindTurnEnded)
	require.Len(t, ends, 2)
	assert.Equal(t, convert.TurnID("chat-b", "u-b2"), ends[1].TurnID, "the open reply's id names the runner's turn")
	assert.Equal(t, ledger.TurnEnded{Status: "interrupted", Reason: group.KindInferred, RunnerID: "run-b"}, fixture.Body[ledger.TurnEnded](t, ends[1]))
	assert.Equal(t, fixture.At(9, 11, 0), ends[1].At)
}

func TestConvertChat_AnInferredInterruptionOfATurnThatEndedIsRestatedByThatEnd(t *testing.T) {
	in := fixture.ChatB()
	in.Interruptions[0].TurnID = "msg-b1"

	res := fixture.Convert(t, in, fixture.Nobody)

	assert.Empty(t, res.Skipped, "the turn's own end restates it: nothing is left out")
	ends := bodies[ledger.TurnEnded](t, res, ledger.KindTurnEnded)
	assert.Equal(t, ledger.ReasonDaemonRestart, ends[1].Reason, "the turn with no reply still ends")
}

func TestConvertChat_ATurnBeginsAfterTheOneBeforeItEnds(t *testing.T) {
	in := fixture.ChatA()
	in.Turns[1].EndedAt = fixture.Ptr(fixture.At(10, 5, 30))

	res := fixture.Convert(t, in, fixture.Nobody)

	var turnOfRow []string
	for _, r := range res.Rows {
		if slices.Contains([]ledger.Kind{ledger.KindTurnStarted, ledger.KindTurnEnded, ledger.KindTurnFailed}, r.Kind) {
			turnOfRow = append(turnOfRow, r.TurnID)
		}
	}
	for i := 0; i+1 < len(turnOfRow); i += 2 {
		assert.Equal(t, turnOfRow[i], turnOfRow[i+1], "each turn ends before the next starts")
	}
}

func TestConvertChat_ARowOfAnUnknownRoleIsSkipped(t *testing.T) {
	in := fixture.ChatB()
	in.Turns = append(in.Turns, turn.Turn{ID: "x-1", ChatID: in.ChatID, Role: "system", Seq: 9, DisplayOrder: 9, StartedAt: fixture.At(9, 20, 0)})

	res := fixture.Convert(t, in, fixture.Nobody)

	assert.Contains(t, res.Skipped, `turn x-1: unknown role "system"`)
}

func TestConvertChat_AReplyEndsTheTurnAsItsStatusSays(t *testing.T) {
	for status, want := range map[string]ledger.Kind{
		group.StatusFailed: ledger.KindTurnFailed, group.StatusInterrupted: ledger.KindTurnEnded, group.StatusAbandoned: ledger.KindTurnEnded,
	} {
		in := fixture.ChatB()
		in.Turns[1].Status = status

		res := fixture.Convert(t, in, fixture.Nobody)

		first := res.Rows[slices.IndexFunc(res.Rows, func(r ledger.Row) bool {
			return r.TurnID == convert.TurnID("chat-b", "u-b1") && (r.Kind == ledger.KindTurnEnded || r.Kind == ledger.KindTurnFailed)
		})]
		assert.Equal(t, want, first.Kind, status)
		if want == ledger.KindTurnEnded {
			assert.Equal(t, ledger.TurnEnded{Status: "interrupted", Reason: status, RunnerID: "run-b"}, fixture.Body[ledger.TurnEnded](t, first))
		}
	}
}

func TestConvertChat_AReplyWithNoPromptIsATurnAndANoticeOutsideOneAMarker(t *testing.T) {
	in := fixture.ChatB()
	in.Turns = in.Turns[1:2]
	in.Turns = append([]turn.Turn{{ID: "n-0", ChatID: in.ChatID, Role: convert.RoleNotice, Text: "rate limited", StartedAt: fixture.At(9, 0, 30)}}, in.Turns...)
	in.Interruptions = nil

	res := fixture.Convert(t, in, fixture.Nobody)

	assert.Empty(t, fixture.RowsOf(res, ledger.KindUserMessage))
	assert.Equal(t, convert.TurnID("chat-b", "msg-b1"), fixture.RowsOf(res, ledger.KindTurnStarted)[0].TurnID)
	assert.Equal(t, []ledger.Marker{{Kind: ledger.MarkerNotification, Detail: "rate limited"}}, bodies[ledger.Marker](t, res, ledger.KindMarker))
}

func TestConvertChat_AReplyWithNoIDIsNamedByItsSeq(t *testing.T) {
	in := fixture.ChatB()
	in.Turns[1].ID = ""

	res := fixture.Convert(t, in, fixture.Nobody)

	assert.Equal(t, "seq-2", bodies[ledger.AssistantText](t, res, ledger.KindAssistantText)[0].MessageID)
}

func TestConvertChat_ANoticeBeforeAnyTurnNamedByAPromptIsAMarker(t *testing.T) {
	in := fixture.ChatB()
	in.Turns[0].Role = convert.RoleNotice
	in.Prompts = []dialogue.Prompt{{RequestID: in.Turns[0].ID, Text: "hi", State: "uncertain", CreatedAt: fixture.At(9, 0, 50), UpdatedAt: fixture.At(9, 0, 55)}}

	res := fixture.Convert(t, in, fixture.Nobody)

	assert.Equal(t, []ledger.Marker{{Kind: ledger.MarkerNotification, Detail: "hi"}}, bodies[ledger.Marker](t, res, ledger.KindMarker))
	assert.Len(t, fixture.RowsOf(res, ledger.KindPromptSettled), 1)
}
