package stop_test

import (
	"testing"

	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/stop"
)

func TestMap_ATurnStopRecordsItsReplyWithItsEnd(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	s := HooksSource()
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

	require.Equal(t, []modelledger.Kind{ledgerrow.KindAssistantText, ledgerrow.KindReasoning, modelledger.KindTurnEnded}, Kinds(rows))
	reply := BodyOf[ledgermessage.AssistantText](t, rows[0])
	assert.Equal(t, "a1", reply.MessageID, "the reply is the turn's last message, recorded once")
	assert.Equal(t, "streamed, finished", reply.Text)
	assert.Equal(t, "thinking", BodyOf[ledgermessage.Reasoning](t, rows[1]).Text)
	end := BodyOf[ledgerturn.Ended](t, rows[2])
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
		before func(*ChatRows)
		closed []int
	}{
		"an end nothing runs past":    {func(*ChatRows) {}, []int{0, 1}},
		"an end a subagent runs past": {startSubagentA, []int{1}},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Typed("go")
			tc.before(c)
			asks := raiseTwoAsks(t, c)

			rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, HooksSource())

			assert.Equal(t, askIDsAt(asks, tc.closed), abandonedAskIDs(t, rows[:len(rows)-1]))
		})
	}
}

func startSubagentA(
	c *ChatRows,
) {
	c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentPre, Subagent: &subagent.Event{ID: "A", AgentType: "x"},
	}, HooksSource())
}

func raiseTwoAsks(
	t *testing.T,
	c *ChatRows,
) (
	asks []ledgerask.Pending,
) {
	t.Helper()
	unheld := HooksSource()
	unheld.Answerable = false
	for i, src := range []ingest.Source{HooksSource(), unheld} {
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
	asks []ledgerask.Pending,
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
		assert.Equal(t, ledgerask.ResolutionAbandoned, BodyOf[session.AskResolved](t, r).Resolution)
		ids = append(ids, BodyOf[session.AskResolved](t, r).AskID)
	}
	return ids
}

func TestMap_AnIdleEndsTheRunningTurn(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookIdle}, HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindTurnEnded}, Kinds(rows))
	assert.Equal(t, ledgerturn.ReasonProviderIdle, BodyOf[ledgerturn.Ended](t, rows[0]).Reason)
}

func TestMap_AnIdleThatEndsTheTurnKeepsWhatItSaid(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), HooksSource())
	s := HooksSource()
	s.Live = ingest.Unrecorded{Answers: []delta.RowDraftText{{TurnID: turnID, ID: "a1", Text: "streamed"}}}

	rows, fx := c.Mapped(canonical.Event{Kind: canonical.HookIdle}, s)

	require.Equal(t, []modelledger.Kind{ledgerrow.KindAssistantText, modelledger.KindAskResolved, modelledger.KindTurnEnded}, Kinds(rows))
	assert.Equal(t, "streamed", BodyOf[ledgermessage.AssistantText](t, rows[0]).Text)
	assert.Equal(t, turnID, fx.Ended)
	assert.Empty(t, c.St.PendingAsks())
}

func TestMap_AnIdleWithNothingRunningEndsNoTurn(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Commit(CrowbarPrompt(t, "req-1", "hello", prompt.DeliveryRestart), CrowbarPrompt(t, "req-2", "/context", prompt.DeliveryRestart))
	c.Mapped(canonical.Event{Kind: canonical.HookCompactPre, TurnID: "compact-1"}, HooksSource())
	c.Mapped(canonical.Event{Kind: canonical.HookCompactPost, TurnID: "compact-1"}, HooksSource())
	src := HooksSource()
	src.Channel = model.ChannelAPI
	rows, fx := c.Mapped(canonical.Event{Kind: canonical.HookIdle}, src)
	assert.Empty(t, rows)
	assert.Empty(t, fx.Ended)
	src = HooksSource()
	src.Command = func(
		text string,
	) bool {
		return text == "/context"
	}
	rows, _ = c.Mapped(canonical.Event{Kind: canonical.HookIdle}, src)
	require.Equal(t, []modelledger.Kind{ledgerrow.KindPromptSettled, ledgerrow.KindPromptSettled}, Kinds(rows))
	assert.Equal(t, []string{prompt.ReasonProviderBuiltin, ledgerprompt.ReasonNotAcknowledged}, []string{BodyOf[ledgerprompt.Settled](t, rows[0]).Reason, BodyOf[ledgerprompt.Settled](t, rows[1]).Reason})
}

func TestMap_ALateTurnStopIsWrittenToItsTurn(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"}, HooksSource())
	s := HooksSource()
	s.Live.Answers = []delta.RowDraftText{{TurnID: turnID, ID: "a1", Text: "the whole final answer"}}

	rows, fx := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1", Message: "late"}, s)

	require.Equal(t, []modelledger.Kind{ledgerrow.KindAssistantText}, Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, "the whole final answer", BodyOf[ledgermessage.AssistantText](t, rows[0]).Text)
	assert.Equal(t, turnID, fx.Ended)
}

func TestSalvage_RecordsWhatNoRowHolds(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	c.Commit(Row(t, ledgerrow.KindAssistantText, turnID, "", ledgermessage.AssistantText{MessageID: "done", Index: ledgermessage.IndexComplete, Text: "x"}))

	rows, err := stop.Salvage(c.St, []delta.RowDraftText{
		{TurnID: turnID, ID: "kept", Text: "said"},
		{TurnID: turnID, ID: "done", Text: "already recorded"},
		{ID: "orphan", Text: "of no turn"},
	})

	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "kept", BodyOf[ledgermessage.AssistantText](t, rows[0]).MessageID)
}

func toolEvent(
	kind string,
	toolKind string,
) canonical.Event {
	return canonical.Event{Kind: kind, TurnID: "pt-1", Tool: &modeltool.Event{
		ID: "c1", Name: "commandExecution", Kind: toolKind, Target: "serve", ShellRef: "p-c1",
	}}
}

func TestMap_ACommandStillRunningWhenItsTurnEndsKeepsTheChatBusy(t *testing.T) {
	const pre, post = canonical.HookToolPre, canonical.HookToolPost
	edit := toolEvent(canonical.HookToolPre, ledgertool.KindEdit)
	edit.Tool.Name = "fileChange"
	tests := []struct {
		name   string
		leaves []string
		before []canonical.Event
		after  []canonical.Event
		want   []string
	}{
		{name: "a command still running", leaves: []string{"commandExecution"}, before: []canonical.Event{toolEvent(pre, ledgertool.KindExecute)}, want: []string{"c1"}},
		{
			name: "it reports its end later, under the old turn", leaves: []string{"commandExecution"},
			before: []canonical.Event{toolEvent(pre, ledgertool.KindExecute)},
			after:  []canonical.Event{toolEvent(post, ledgertool.KindExecute)},
			want:   []string{},
		},
		{
			name: "a command that finished", leaves: []string{"commandExecution"},
			before: []canonical.Event{toolEvent(pre, ledgertool.KindExecute), toolEvent(post, ledgertool.KindExecute)},
			want:   []string{},
		},
		{
			name: "it reports its end after a later turn", leaves: []string{"commandExecution"},
			before: []canonical.Event{toolEvent(pre, ledgertool.KindExecute)},
			after: []canonical.Event{
				{Kind: canonical.HookTurnStop, TurnID: "pt-2"}, toolEvent(post, ledgertool.KindExecute),
			},
			want: []string{},
		},
		{name: "a call that is not one that goes on", leaves: []string{"commandExecution"}, before: []canonical.Event{edit}, want: []string{}},
		{name: "a command the provider calls a read", leaves: []string{"commandExecution"}, before: []canonical.Event{toolEvent(pre, ledgertool.KindRead)}, want: []string{"c1"}},
		{name: "a provider whose commands end with the turn", before: []canonical.Event{toolEvent(pre, ledgertool.KindExecute)}, want: []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.ElementsMatch(t, tc.want, running(t, tc.leaves, tc.before, tc.after))
		})
	}
}

func running(
	t *testing.T,
	leaves []string,
	before []canonical.Event,
	after []canonical.Event,
) []string {
	t.Helper()
	c := LiveChatRows(t)
	c.Typed("go")
	source := HooksSource()
	stopped := append(before, canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1", LeavesRunning: leaves})
	for _, ev := range append(stopped, after...) {
		c.Mapped(ev, source)
	}
	return c.St.LiveShells()
}
