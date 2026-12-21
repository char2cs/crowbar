package stop_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/stop"
)

func TestMap_ATurnStopRecordsItsReplyWithItsEnd(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	s := mapfix.HooksSource()
	s.Live = ingest.Unrecorded{
		Answers: []delta.RowDraftText{
			{TurnID: turnID, ID: "a1", Text: "streamed"},
			{TurnID: "other", ID: "a2", Text: "of another turn"},
			{TurnID: turnID, Scope: "A", ID: "a3", Text: "a subagent's"},
		},
		Reasoning: []delta.RowDraftText{{TurnID: turnID, ID: "r1", Text: "thinking"}},
		Diff:      []delta.RowDraftText{{TurnID: turnID, ID: turnID, Text: "+x"}},
	}

	rows, fx := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1", Message: "streamed, finished", Effort: "high"}, s)

	require.Equal(t, []modelledger.Kind{ledger.KindAssistantText, ledger.KindReasoning, modelledger.KindTurnEnded}, mapfix.Kinds(rows))
	reply := mapfix.BodyOf[ledger.AssistantText](t, rows[0])
	assert.Equal(t, "a1", reply.MessageID, "the reply is the turn's last message, recorded once")
	assert.Equal(t, "streamed, finished", reply.Text)
	assert.Equal(t, "thinking", mapfix.BodyOf[ledger.Reasoning](t, rows[1]).Text)
	end := mapfix.BodyOf[ledger.TurnEnded](t, rows[2])
	assert.Equal(t, "+x", end.Diff)
	assert.Equal(t, "high", end.Effort)
	assert.Equal(t, turnID, fx.Ended)
	_, running := c.St.RunningTurn()
	assert.False(t, running)
}

func TestMap_ATurnsEndAbandonsTheAsksNothingElseHolds(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		before func(*mapfix.ChatRows)
		closed []int
	}{
		"an end nothing runs past":    {func(*mapfix.ChatRows) {}, []int{0, 1}},
		"an end a subagent runs past": {startSubagentA, []int{1}},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := mapfix.LiveChatRows(t)
			c.Typed("go")
			tc.before(c)
			asks := raiseTwoAsks(t, c)

			rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, mapfix.HooksSource())

			assert.Equal(t, askIDsAt(asks, tc.closed), abandonedAskIDs(t, rows[:len(rows)-1]))
		})
	}
}

func startSubagentA(
	c *mapfix.ChatRows,
) {
	c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentPre, Subagent: &subagent.Event{ID: "A", AgentType: "x"},
	}, mapfix.HooksSource())
}

func raiseTwoAsks(
	t *testing.T,
	c *mapfix.ChatRows,
) (
	asks []ledger.PendingAsk,
) {
	t.Helper()
	unheld := mapfix.HooksSource()
	unheld.Answerable = false
	for i, src := range []ingest.Source{mapfix.HooksSource(), unheld} {
		c.Mapped(canonical.Event{
			Kind:   canonical.HookPermission,
			Choice: &choice.Prompt{Kind: "tool_permission", ToolName: []string{"Bash", "Read"}[i]},
		}, src)
	}
	asks = c.St.PendingAsks()
	require.Len(t, asks, 2)
	return asks
}

func askIDsAt(
	asks []ledger.PendingAsk,
	indexes []int,
) (
	ids []string,
) {
	for _, i := range indexes {
		ids = append(ids, asks[i].AskID)
	}
	return ids
}

func abandonedAskIDs(
	t *testing.T,
	rows []modelledger.Row,
) (
	ids []string,
) {
	t.Helper()
	for _, r := range rows {
		require.Equal(t, modelledger.KindAskResolved, r.Kind)
		assert.Equal(t, ledger.ResolutionAbandoned, mapfix.BodyOf[session.AskResolved](t, r).Resolution)
		ids = append(ids, mapfix.BodyOf[session.AskResolved](t, r).AskID)
	}
	return ids
}

func TestMap_AnIdleEndsTheRunningTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookIdle}, mapfix.HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindTurnEnded}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.ReasonProviderIdle, mapfix.BodyOf[ledger.TurnEnded](t, rows[0]).Reason)
}

func TestMap_AnIdleThatEndsTheTurnKeepsWhatItSaid(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(mapfix.Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), mapfix.HooksSource())
	s := mapfix.HooksSource()
	s.Live = ingest.Unrecorded{Answers: []delta.RowDraftText{{TurnID: turnID, ID: "a1", Text: "streamed"}}}

	rows, fx := c.Mapped(canonical.Event{Kind: canonical.HookIdle}, s)

	require.Equal(t, []modelledger.Kind{ledger.KindAssistantText, modelledger.KindAskResolved, modelledger.KindTurnEnded}, mapfix.Kinds(rows))
	assert.Equal(t, "streamed", mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Text)
	assert.Equal(t, turnID, fx.Ended)
	assert.Empty(t, c.St.PendingAsks())
}

func TestMap_AnIdleWithNothingRunningEndsNoTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(mapfix.CrowbarPrompt(t, "req-1", "hello", prompt.DeliveryRestart), mapfix.CrowbarPrompt(t, "req-2", "/context", prompt.DeliveryRestart))
	c.Mapped(canonical.Event{Kind: canonical.HookCompactPre, TurnID: "compact-1"}, mapfix.HooksSource())
	c.Mapped(canonical.Event{Kind: canonical.HookCompactPost, TurnID: "compact-1"}, mapfix.HooksSource())
	src := mapfix.HooksSource()
	src.Channel = model.ChannelAPI
	rows, fx := c.Mapped(canonical.Event{Kind: canonical.HookIdle}, src)
	assert.Empty(t, rows)
	assert.Empty(t, fx.Ended)
	src = mapfix.HooksSource()
	src.Command = func(
		text string,
	) bool {
		return text == "/context"
	}
	rows, _ = c.Mapped(canonical.Event{Kind: canonical.HookIdle}, src)
	require.Equal(t, []modelledger.Kind{ledger.KindPromptSettled, ledger.KindPromptSettled}, mapfix.Kinds(rows))
	assert.Equal(t, []string{prompt.ReasonProviderBuiltin, ledger.ReasonNotAcknowledged}, []string{mapfix.BodyOf[ledger.PromptSettled](t, rows[0]).Reason, mapfix.BodyOf[ledger.PromptSettled](t, rows[1]).Reason})
}

func TestMap_ALateTurnStopIsWrittenToItsTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"}, mapfix.HooksSource())
	s := mapfix.HooksSource()
	s.Live.Answers = []delta.RowDraftText{{TurnID: turnID, ID: "a1", Text: "the whole final answer"}}

	rows, fx := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1", Message: "late"}, s)

	require.Equal(t, []modelledger.Kind{ledger.KindAssistantText}, mapfix.Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, "the whole final answer", mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Text)
	assert.Equal(t, turnID, fx.Ended)
}

func TestSalvage_RecordsWhatNoRowHolds(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	c.Commit(mapfix.Row(t, ledger.KindAssistantText, turnID, "", ledger.AssistantText{MessageID: "done", Index: ledger.IndexComplete, Text: "x"}))

	rows, err := stop.Salvage(c.St, []delta.RowDraftText{
		{TurnID: turnID, ID: "kept", Text: "said"},
		{TurnID: turnID, ID: "done", Text: "already recorded"},
		{ID: "orphan", Text: "of no turn"},
	})

	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "kept", mapfix.BodyOf[ledger.AssistantText](t, rows[0]).MessageID)
}
