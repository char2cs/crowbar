package convert_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestConvertChat_InterruptionsAndChoicesAreNotAnswerable(t *testing.T) {
	res := fixture.Convert(t, fixture.ChatA(), fixture.Nobody)

	markers := bodies[ledger.Marker](t, res, ledger.KindMarker)
	assert.Equal(t, []ledger.Marker{{Kind: ledger.MarkerCompactionStarted}, {Kind: ledger.MarkerCompactionEnded}}, markers)
	open, _ := fold(res).Compaction()
	assert.False(t, open)
	assert.NotContains(t, res.Skipped, "interruption i-2: permission, restated by its choice",
		"its choice restates the interruption: nothing of it is left out")
	asks := bodies[ledger.Ask](t, res, ledger.KindAsk)
	require.Len(t, asks, 1)
	assert.Equal(t, ledger.Ask{
		AskID: "ch-1", Event: convert.KindPermission, Kind: "tool_permission", ToolID: "t-1", ToolName: "Read", Title: "Allow Read?",
		Options: json.RawMessage(`[{"id":"allow","kind":"allow","label":"Allow"}]`),
	}, asks[0], "no CLI holds a legacy ask, so none is answerable")
	assert.Equal(t, []ledger.AskResolved{{AskID: "ch-1", Resolution: ledger.ResolutionAnswered, OptionIDs: []string{"allow"}}},
		bodies[ledger.AskResolved](t, res, ledger.KindAskResolved))
	assert.Empty(t, fold(res).PendingAsks())
}

func TestConvertChat_AnAskNeverResolvedIsAbandonedWithItsTurn(t *testing.T) {
	in := fixture.ChatA()
	in.Choices[0].ResolvedAt, in.Choices[0].Resolution = nil, ""

	res := fixture.Convert(t, in, fixture.Nobody)

	resolved := fixture.RowsOf(res, ledger.KindAskResolved)
	require.Len(t, resolved, 1)
	assert.Equal(t, ledger.ResolutionAbandoned, fixture.Body[ledger.AskResolved](t, resolved[0]).Resolution)
	assert.Equal(t, fixture.RowsOf(res, ledger.KindTurnEnded)[0].At, resolved[0].At)
}

func TestConvertChat_UnfinishedPromptsAreSettledNeverReplayed(t *testing.T) {
	in := fixture.ChatA()
	in.Prompts = append(in.Prompts,
		dialogue.Prompt{RequestID: "req-f", Text: "refused", State: "failed", CreatedAt: fixture.At(10, 21, 0), UpdatedAt: fixture.At(10, 21, 1)},
		dialogue.Prompt{RequestID: "req-s", Text: "retired", State: "settled", CreatedAt: fixture.At(10, 22, 0), UpdatedAt: fixture.At(10, 22, 1)},
		dialogue.Prompt{RequestID: "req-a", Text: "no turn", State: convert.PromptAccepted, CreatedAt: fixture.At(10, 23, 0)},
	)

	res := fixture.Convert(t, in, fixture.Nobody)

	assert.Equal(t, []ledger.PromptSettled{
		{RequestID: "req-9", Reason: ledger.ReasonDaemonRestart},
		{RequestID: "req-f", Reason: ledger.ReasonDeliveryFailed},
		{RequestID: "req-s", Reason: ledger.ReasonNotAcknowledged},
	}, bodies[ledger.PromptSettled](t, res, ledger.KindPromptSettled))
	st := fold(res)
	assert.Empty(t, st.PendingPrompts())
	lost, ok := st.Receipt("req-9")
	require.True(t, ok)
	assert.Equal(t, "lost prompt", lost.Text, "the transcript still shows it")
	assert.Equal(t, ledger.PromptStatusSettled, lost.Status)
	accepted, _ := st.Receipt("req-1")
	assert.Equal(t, ledger.PromptStatusDelivered, accepted.Status, "an accepted prompt is its turn")
	assert.Contains(t, res.Skipped, "prompt req-a: accepted, and no turn holds it")
}

func TestConvertChat_ALegacyLiveRunnerIsAdopted(t *testing.T) {
	in := fixture.ChatB()
	in.Runners = []dialogue.Runner{{ID: "run-b", ChatID: in.ChatID, ProviderID: "codex"}}

	res := fixture.Convert(t, in, fixture.Nobody)

	last := res.Rows[len(res.Rows)-1]
	assert.Equal(t, ledger.RunnerStarted{RunnerID: "run-b", Provider: "codex"}, fixture.Body[ledger.RunnerStarted](t, last))
	st := fold(res)
	require.NoError(t, convert.AtRest(st, map[string]bool{"run-b": true}))
	require.ErrorIs(t, convert.AtRest(st, nil), convert.ErrNotAtRest)
	assert.True(t, st.HasOpenWork())
}

func TestConvertChat_ARunnerIsDatedByItsStartWhenThatIsLater(t *testing.T) {
	lone := legacychat.Chat{ChatID: "chat-r", Runners: []dialogue.Runner{{ID: "run-r", ChatID: "chat-r", ProviderID: "codex", StartedAt: fixture.At(8, 0, 0)}}}
	assert.Equal(t, fixture.At(8, 0, 0), fixture.Convert(t, lone, fixture.Nobody).Rows[0].At)

	in := fixture.ChatB()
	in.Runners = []dialogue.Runner{
		{ID: "run-early", ChatID: in.ChatID, ProviderID: "codex", StartedAt: fixture.At(8, 0, 0)},
		{ID: "run-late", ChatID: in.ChatID, ProviderID: "codex", StartedAt: fixture.At(23, 0, 0)},
	}
	rows := fixture.RowsOf(fixture.Convert(t, in, fixture.Nobody), ledger.KindRunnerStarted)
	require.Len(t, rows, 2)
	assert.Equal(t, fixture.At(9, 11, 0), rows[0].At, "after everything else the chat recorded")
	assert.Equal(t, fixture.At(23, 0, 0), rows[1].At)
}

func TestConvertChat_UnreadableColumnsAndUnknownKindsAreNamed(t *testing.T) {
	in := fixture.ChatA()
	in.Tools[0].Locations = "{broken"
	in.Subagents[0].Messages = "{broken"
	in.Turns[1].Plan = "{broken"
	in.Choices[0].AnsweredOptionIDs = "{broken"
	in.Choices[0].Kind = convert.ChoiceElicit
	in.Interruptions = append(in.Interruptions, turn.Interruption{ID: "i-9", ChatID: in.ChatID, Kind: "weather", At: fixture.At(10, 9, 0)})
	in.Prompts = append(in.Prompts, dialogue.Prompt{RequestID: "req-q", State: "queued", CreatedAt: fixture.At(10, 25, 0)})

	res := fixture.Convert(t, in, fixture.Nobody)

	for _, prefix := range []string{
		"tool t-1: locations unreadable", "subagent sa-1: messages unreadable", "turn req-1: plan unreadable",
		"choice ch-1: answered options unreadable",
	} {
		assert.True(t, slices.ContainsFunc(res.Skipped, func(s string) bool { return strings.HasPrefix(s, prefix) }), prefix)
	}
	assert.Contains(t, res.Skipped, `interruption i-9: unknown kind "weather"`)
	assert.Contains(t, res.Skipped, "prompt req-q: unknown state queued")
	assert.Equal(t, convert.KindElicitation, bodies[ledger.Ask](t, res, ledger.KindAsk)[0].Event)
	assert.Len(t, fixture.RowsOf(res, ledger.KindToolCall), 4, "the calls are still restated")
}

func TestConvertChat_WhatCouldNotBeReadIsCountedInOneMarker(t *testing.T) {
	in := fixture.ChatA()
	in.Unreadable = []string{"agent_turns u-9: seq \"x\": invalid syntax"}
	in.Choices[0].Options = "{broken"
	in.Choices[0].Schema = "[1,"

	res := fixture.Convert(t, in, fixture.Nobody)

	markers := bodies[ledger.Marker](t, res, ledger.KindMarker)
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerUnreadable, Detail: "3 legacy records could not be converted", Records: res.Skipped}, markers[len(markers)-1])
	assert.Contains(t, res.Skipped, "choice ch-1: options unreadable")
	assert.Contains(t, res.Skipped, "choice ch-1: schema unreadable")
	for _, m := range bodies[ledger.Marker](t, fixture.Convert(t, fixture.ChatA(), fixture.Nobody), ledger.KindMarker) {
		assert.NotEqual(t, ledger.MarkerUnreadable, m.Kind, "a chat read in full shows none")
	}
}

func TestConvertChat_EveryRecordLeftOutIsCounted(t *testing.T) {
	in := fixture.ChatA()
	in.Turns = append(in.Turns, turn.Turn{ID: "x-1", ChatID: in.ChatID, Role: "abc", Text: "what is 2+2", StartedAt: fixture.At(10, 50, 0)})
	in.Tools = append(in.Tools, turn.Tool{ID: "t-9", ChatID: in.ChatID, TurnID: "nowhere", StartedAt: fixture.At(10, 3, 0)})
	in.Subagents = append(in.Subagents, turn.Subagent{ID: "sa-9", ChatID: in.ChatID, TurnID: "nowhere", StartedAt: fixture.At(10, 3, 0)})
	in.Interruptions = append(in.Interruptions, turn.Interruption{ID: "i-9", ChatID: in.ChatID, Kind: "weather", At: fixture.At(10, 9, 0)})
	in.Choices = append(in.Choices, dialogue.Choice{ChatID: in.ChatID, At: fixture.At(10, 9, 0)})
	in.Prompts = append(in.Prompts, dialogue.Prompt{RequestID: "req-q", State: "queued", CreatedAt: fixture.At(10, 25, 0)})

	res := fixture.Convert(t, in, fixture.Nobody)

	markers := bodies[ledger.Marker](t, res, ledger.KindMarker)
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerUnreadable, Detail: "6 legacy records could not be converted", Records: res.Skipped}, markers[len(markers)-1])
	assert.Equal(t, 6, res.LeftOut)
	assert.Len(t, res.Skipped, res.LeftOut, "each record named is one the marker counts")
}

func TestAtRest_NamesTheWorkLeftOpen(t *testing.T) {
	row := func(
		kind ledger.Kind,
		turnID string,
		scope string,
		b any,
	) ledger.Row {
		r, err := ledger.NewRow(kind, turnID, scope, b)
		require.NoError(t, err)
		return r
	}
	for name, rows := range map[string][]ledger.Row{
		"turn":     {row(ledger.KindTurnStarted, "T1", "", ledger.TurnStarted{})},
		"prompt":   {row(ledger.KindUserMessage, "T1", "", ledger.UserMessage{RequestID: "r1", Origin: ledger.OriginCrowbar})},
		"subagent": {row(ledger.KindSubagent, "T1", "sa", ledger.SubagentBody{Phase: ledger.SubagentStart})},
	} {
		for i := range rows {
			rows[i].Seq = int64(i + 1)
		}
		err := convert.AtRest(ledger.Fold("c", rows), nil)
		require.ErrorIs(t, err, convert.ErrNotAtRest, name)
		assert.Contains(t, err.Error(), name)
	}
}
