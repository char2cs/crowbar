package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestMap_ATurnStopRecordsItsReplyWithItsEnd(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	s := hooksSource()
	s.Live = transcript.RowUnrecorded{
		Answers: []transcript.RowDraftText{
			{TurnID: turnID, ID: "a1", Text: "streamed"},
			{TurnID: "other", ID: "a2", Text: "of another turn"},
			{TurnID: turnID, Scope: "A", ID: "a3", Text: "a subagent's"},
		},
		Reasoning: []transcript.RowDraftText{{TurnID: turnID, ID: "r1", Text: "thinking"}},
		Diff:      []transcript.RowDraftText{{TurnID: turnID, ID: turnID, Text: "+x"}},
	}

	rows, fx := c.mapped(canonical.Event{Kind: hook.TurnStop, TurnID: "pt-1", Message: "streamed, finished", Effort: "high"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindReasoning, ledger.KindTurnEnded}, kinds(rows))
	reply := bodyOf[ledger.AssistantText](t, rows[0])
	assert.Equal(t, "a1", reply.MessageID, "the reply is the turn's last message, recorded once")
	assert.Equal(t, "streamed, finished", reply.Text)
	assert.Equal(t, "thinking", bodyOf[ledger.Reasoning](t, rows[1]).Text)
	end := bodyOf[ledger.TurnEnded](t, rows[2])
	assert.Equal(t, "+x", end.Diff)
	assert.Equal(t, "high", end.Effort)
	assert.Equal(t, turnID, fx.Ended)
	_, running := c.st.RunningTurn()
	assert.False(t, running)
}

func TestMap_ATurnsEndAbandonsTheAsksNothingElseHolds(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		before func(*chatRows)
		closed []int
	}{
		"an end nothing runs past":    {func(*chatRows) {}, []int{0, 1}},
		"an end a subagent runs past": {startSubagentA, []int{1}},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := liveChatRows(t)
			c.typed("go")
			tc.before(c)
			asks := raiseTwoAsks(t, c)

			rows, _ := c.mapped(canonical.Event{Kind: hook.TurnStop}, hooksSource())

			assert.Equal(t, askIDsAt(asks, tc.closed), abandonedAskIDs(t, rows[:len(rows)-1]))
		})
	}
}

func startSubagentA(
	c *chatRows,
) {
	c.mapped(canonical.Event{
		Kind: hook.SubagentPre, Subagent: &subagent.Event{ID: "A", AgentType: "x"},
	}, hooksSource())
}

func raiseTwoAsks(
	t *testing.T,
	c *chatRows,
) (
	asks []ledger.PendingAsk,
) {
	t.Helper()
	unheld := hooksSource()
	unheld.Answerable = false
	for i, src := range []transcript.RowSource{hooksSource(), unheld} {
		c.mapped(canonical.Event{
			Kind:   hook.Permission,
			Choice: &choice.Prompt{Kind: "tool_permission", ToolName: []string{"Bash", "Read"}[i]},
		}, src)
	}
	asks = c.st.PendingAsks()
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
	rows []ledger.Row,
) (
	ids []string,
) {
	t.Helper()
	for _, r := range rows {
		require.Equal(t, ledger.KindAskResolved, r.Kind)
		assert.Equal(t, ledger.ResolutionAbandoned, bodyOf[ledger.AskResolved](t, r).Resolution)
		ids = append(ids, bodyOf[ledger.AskResolved](t, r).AskID)
	}
	return ids
}

func TestMap_AnIdleEndsTheRunningTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")

	rows, _ := c.mapped(canonical.Event{Kind: hook.Idle}, hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindTurnEnded}, kinds(rows))
	assert.Equal(t, ledger.ReasonProviderIdle, bodyOf[ledger.TurnEnded](t, rows[0]).Reason)
}

func TestMap_AnIdleThatEndsTheTurnKeepsWhatItSaid(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	c.mapped(permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), hooksSource())
	s := hooksSource()
	s.Live = transcript.RowUnrecorded{Answers: []transcript.RowDraftText{{TurnID: turnID, ID: "a1", Text: "streamed"}}}

	rows, fx := c.mapped(canonical.Event{Kind: hook.Idle}, s)

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindAskResolved, ledger.KindTurnEnded}, kinds(rows))
	assert.Equal(t, "streamed", bodyOf[ledger.AssistantText](t, rows[0]).Text)
	assert.Equal(t, turnID, fx.Ended)
	assert.Empty(t, c.st.PendingAsks())
}

func TestMap_AnIdleWithNothingRunningEndsNoTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.commit(crowbarPrompt(t, "req-1", "hello", ledger.DeliveryRestart), crowbarPrompt(t, "req-2", "/context", ledger.DeliveryRestart))
	c.mapped(canonical.Event{Kind: hook.CompactPre, TurnID: "compact-1"}, hooksSource())
	c.mapped(canonical.Event{Kind: hook.CompactPost, TurnID: "compact-1"}, hooksSource())
	src := hooksSource()
	src.Channel = session.ChannelAPI
	rows, fx := c.mapped(canonical.Event{Kind: hook.Idle}, src)
	assert.Empty(t, rows)
	assert.Empty(t, fx.Ended)
	src = hooksSource()
	src.Command = func(
		text string,
	) bool {
		return text == "/context"
	}
	rows, _ = c.mapped(canonical.Event{Kind: hook.Idle}, src)
	require.Equal(t, []ledger.Kind{ledger.KindPromptSettled, ledger.KindPromptSettled}, kinds(rows))
	assert.Equal(t, []string{ledger.ReasonProviderBuiltin, ledger.ReasonNotAcknowledged}, []string{bodyOf[ledger.PromptSettled](t, rows[0]).Reason, bodyOf[ledger.PromptSettled](t, rows[1]).Reason})
}

func TestMap_ALateTurnStopIsWrittenToItsTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	c.mapped(canonical.Event{Kind: hook.TurnStop, TurnID: "pt-1"}, hooksSource())
	s := hooksSource()
	s.Live.Answers = []transcript.RowDraftText{{TurnID: turnID, ID: "a1", Text: "the whole final answer"}}

	rows, fx := c.mapped(canonical.Event{Kind: hook.TurnStop, TurnID: "pt-1", Message: "late"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, "the whole final answer", bodyOf[ledger.AssistantText](t, rows[0]).Text)
	assert.Equal(t, turnID, fx.Ended)
}

func TestSalvage_RecordsWhatNoRowHolds(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	c.commit(row(t, ledger.KindAssistantText, turnID, "", ledger.AssistantText{MessageID: "done", Index: ledger.IndexComplete, Text: "x"}))

	rows, err := transcript.Salvage(c.st, []transcript.RowDraftText{
		{TurnID: turnID, ID: "kept", Text: "said"},
		{TurnID: turnID, ID: "done", Text: "already recorded"},
		{ID: "orphan", Text: "of no turn"},
	})

	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "kept", bodyOf[ledger.AssistantText](t, rows[0]).MessageID)
}
