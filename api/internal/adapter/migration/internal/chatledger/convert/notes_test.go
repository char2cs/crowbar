package convert_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrunner "github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestConvertChat_InterruptionsAndChoicesAreNotAnswerable(t *testing.T) {
	res := Convert(t, ledgercorpus.ChatA(), ledgercorpus.Nobody)

	markers := bodies[ledgermarker.Marker](t, res, ledgerrow.KindMarker)
	assert.Equal(t, []ledgermarker.Marker{{Kind: ledgermarker.CompactionStarted}, {Kind: ledgermarker.CompactionEnded}}, markers)
	open, _ := fold(res).Compaction()
	assert.False(t, open)
	assert.NotContains(t, res.Skipped, "interruption i-2: permission, restated by its choice",
		"its choice restates the interruption: nothing of it is left out")
	asks := bodies[ledgerask.Ask](t, res, ledgerrow.KindAsk)
	require.Len(t, asks, 1)
	assert.Equal(t, ledgerask.Ask{
		AskID: "ch-1", Event: convert.KindPermission, Kind: "tool_permission", ToolID: "t-1", ToolName: "Read", Title: "Allow Read?",
		Options: json.RawMessage(`[{"id":"allow","kind":"allow","label":"Allow"}]`),
	}, asks[0], "no CLI holds a legacy ask, so none is answerable")
	assert.Equal(t, []ledgerask.Resolved{{AskID: "ch-1", Resolution: ledgerask.ResolutionAnswered, OptionIDs: []string{"allow"}}},
		bodies[ledgerask.Resolved](t, res, ledgerrow.KindAskResolved))
	assert.Empty(t, fold(res).PendingAsks())
}

func TestConvertChat_AnAskNeverResolvedIsAbandonedWithItsTurn(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Choices[0].ResolvedAt, in.Choices[0].Resolution = nil, ""

	res := Convert(t, in, ledgercorpus.Nobody)

	resolved := ledgercorpus.RowsOf(res, ledgerrow.KindAskResolved)
	require.Len(t, resolved, 1)
	assert.Equal(t, ledgerask.ResolutionAbandoned, ledgercorpus.Body[ledgerask.Resolved](t, resolved[0]).Resolution)
	assert.Equal(t, ledgercorpus.RowsOf(res, ledgerrow.KindTurnEnded)[0].At, resolved[0].At)
}

func TestConvertChat_UnfinishedPromptsAreSettledNeverReplayed(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Prompts = append(in.Prompts,
		dialogue.Prompt{RequestID: "req-f", Text: "refused", State: "failed", CreatedAt: ledgercorpus.At(10, 21, 0), UpdatedAt: ledgercorpus.At(10, 21, 1)},
		dialogue.Prompt{RequestID: "req-s", Text: "retired", State: "settled", CreatedAt: ledgercorpus.At(10, 22, 0), UpdatedAt: ledgercorpus.At(10, 22, 1)},
		dialogue.Prompt{RequestID: "req-a", Text: "no turn", State: convert.PromptAccepted, CreatedAt: ledgercorpus.At(10, 23, 0)},
	)

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Equal(t, []ledgerprompt.Settled{
		{RequestID: "req-9", Reason: ledgerprompt.ReasonDaemonRestart},
		{RequestID: "req-f", Reason: ledgerprompt.ReasonDeliveryFailed},
		{RequestID: "req-s", Reason: ledgerprompt.ReasonNotAcknowledged},
	}, bodies[ledgerprompt.Settled](t, res, ledgerrow.KindPromptSettled))
	st := fold(res)
	assert.Empty(t, st.PendingPrompts())
	lost, ok := st.Receipt("req-9")
	require.True(t, ok)
	assert.Equal(t, "lost prompt", lost.Text, "the transcript still shows it")
	assert.Equal(t, ledgerprompt.StatusSettled, lost.Status)
	accepted, _ := st.Receipt("req-1")
	assert.Equal(t, ledgerprompt.StatusDelivered, accepted.Status, "an accepted prompt is its turn")
	assert.Contains(t, res.Skipped, "prompt req-a: accepted, and no turn holds it")
}

func TestConvertChat_ALegacyLiveRunnerIsAdopted(t *testing.T) {
	in := ledgercorpus.ChatB()
	in.Runners = []dialogue.Runner{{ID: "run-b", ChatID: in.ChatID, ProviderID: "codex"}}

	res := Convert(t, in, ledgercorpus.Nobody)

	last := res.Rows[len(res.Rows)-1]
	assert.Equal(t, ledgerrunner.Started{RunnerID: "run-b", Provider: "codex"}, ledgercorpus.Body[ledgerrunner.Started](t, last))
	st := fold(res)
	require.NoError(t, convert.AtRest(st, map[string]struct{}{"run-b": {}}))
	require.ErrorIs(t, convert.AtRest(st, nil), convert.ErrNotAtRest)
	assert.True(t, st.HasOpenWork())
}

func TestConvertChat_ARunnerIsDatedByItsStartWhenThatIsLater(t *testing.T) {
	lone := chat.Chat{ChatID: "chat-r", Runners: []dialogue.Runner{{ID: "run-r", ChatID: "chat-r", ProviderID: "codex", StartedAt: ledgercorpus.At(8, 0, 0)}}}
	assert.Equal(t, ledgercorpus.At(8, 0, 0), Convert(t, lone, ledgercorpus.Nobody).Rows[0].At)

	in := ledgercorpus.ChatB()
	in.Runners = []dialogue.Runner{
		{ID: "run-early", ChatID: in.ChatID, ProviderID: "codex", StartedAt: ledgercorpus.At(8, 0, 0)},
		{ID: "run-late", ChatID: in.ChatID, ProviderID: "codex", StartedAt: ledgercorpus.At(23, 0, 0)},
	}
	rows := ledgercorpus.RowsOf(Convert(t, in, ledgercorpus.Nobody), ledgerrow.KindRunnerStarted)
	require.Len(t, rows, 2)
	assert.Equal(t, ledgercorpus.At(9, 11, 0), rows[0].At, "after everything else the chat recorded")
	assert.Equal(t, ledgercorpus.At(23, 0, 0), rows[1].At)
}

func TestConvertChat_UnreadableColumnsAndUnknownKindsAreNamed(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Tools[0].Locations = "{broken"
	in.Subagents[0].Messages = "{broken"
	in.Turns[1].Plan = "{broken"
	in.Choices[0].AnsweredOptionIDs = "{broken"
	in.Choices[0].Kind = convert.ChoiceElicit
	in.Interruptions = append(in.Interruptions, turn.Interruption{ID: "i-9", ChatID: in.ChatID, Kind: "weather", At: ledgercorpus.At(10, 9, 0)})
	in.Prompts = append(in.Prompts, dialogue.Prompt{RequestID: "req-q", State: "queued", CreatedAt: ledgercorpus.At(10, 25, 0)})

	res := Convert(t, in, ledgercorpus.Nobody)

	for _, prefix := range []string{
		"tool t-1: locations unreadable", "subagent sa-1: messages unreadable", "turn req-1: plan unreadable",
		"choice ch-1: answered options unreadable",
	} {
		assert.True(t, slices.ContainsFunc(res.Skipped, func(s string) bool { return strings.HasPrefix(s, prefix) }), prefix)
	}
	assert.Contains(t, res.Skipped, `interruption i-9: unknown kind "weather"`)
	assert.Contains(t, res.Skipped, "prompt req-q: unknown state queued")
	assert.Equal(t, convert.KindElicitation, bodies[ledgerask.Ask](t, res, ledgerrow.KindAsk)[0].Event)
	assert.Len(t, ledgercorpus.RowsOf(res, ledgerrow.KindToolCall), 4, "the calls are still restated")
}

func TestConvertChat_WhatCouldNotBeReadIsCountedInOneMarker(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Unreadable = []string{"agent_turns u-9: seq \"x\": invalid syntax"}
	in.Choices[0].Options = "{broken"
	in.Choices[0].Schema = "[1,"

	res := Convert(t, in, ledgercorpus.Nobody)

	markers := bodies[ledgermarker.Marker](t, res, ledgerrow.KindMarker)
	assert.Equal(t, ledgermarker.Marker{Kind: ledgermarker.Unreadable, Detail: "3 legacy records could not be converted", Records: res.Skipped}, markers[len(markers)-1])
	assert.Contains(t, res.Skipped, "choice ch-1: options unreadable")
	assert.Contains(t, res.Skipped, "choice ch-1: schema unreadable")
	for _, m := range bodies[ledgermarker.Marker](t, Convert(t, ledgercorpus.ChatA(), ledgercorpus.Nobody), ledgerrow.KindMarker) {
		assert.NotEqual(t, ledgermarker.Unreadable, m.Kind, "a chat read in full shows none")
	}
}

func TestConvertChat_EveryRecordLeftOutIsCounted(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Turns = append(in.Turns, turn.Turn{ID: "x-1", ChatID: in.ChatID, Role: "abc", Text: "what is 2+2", StartedAt: ledgercorpus.At(10, 50, 0)})
	in.Tools = append(in.Tools, turn.Tool{ID: "t-9", ChatID: in.ChatID, TurnID: "nowhere", StartedAt: ledgercorpus.At(10, 3, 0)})
	in.Subagents = append(in.Subagents, turn.Subagent{ID: "sa-9", ChatID: in.ChatID, TurnID: "nowhere", StartedAt: ledgercorpus.At(10, 3, 0)})
	in.Interruptions = append(in.Interruptions, turn.Interruption{ID: "i-9", ChatID: in.ChatID, Kind: "weather", At: ledgercorpus.At(10, 9, 0)})
	in.Choices = append(in.Choices, dialogue.Choice{ChatID: in.ChatID, At: ledgercorpus.At(10, 9, 0)})
	in.Prompts = append(in.Prompts, dialogue.Prompt{RequestID: "req-q", State: "queued", CreatedAt: ledgercorpus.At(10, 25, 0)})

	res := Convert(t, in, ledgercorpus.Nobody)

	markers := bodies[ledgermarker.Marker](t, res, ledgerrow.KindMarker)
	assert.Equal(t, ledgermarker.Marker{Kind: ledgermarker.Unreadable, Detail: "6 legacy records could not be converted", Records: res.Skipped}, markers[len(markers)-1])
	assert.Equal(t, 6, res.LeftOut)
	assert.Len(t, res.Skipped, res.LeftOut, "each record named is one the marker counts")
}

func TestAtRest_NamesTheWorkLeftOpen(t *testing.T) {
	row := func(
		kind ledgerrow.Kind,
		turnID string,
		scope string,
		b any,
	) ledgerrow.Row {
		r, err := ledgerrow.NewRow(kind, turnID, scope, b)
		require.NoError(t, err)
		return r
	}
	for name, rows := range map[string][]ledgerrow.Row{
		"turn":     {row(ledgerrow.KindTurnStarted, "T1", "", ledgerturn.Started{})},
		"prompt":   {row(ledgerrow.KindUserMessage, "T1", "", ledgerprompt.UserMessage{RequestID: "r1", Origin: ledgerprompt.OriginCrowbar})},
		"subagent": {row(ledgerrow.KindSubagent, "T1", "sa", ledgersubagent.Body{Phase: ledgersubagent.Start})},
	} {
		for i := range rows {
			rows[i].Seq = int64(i + 1)
		}
		err := convert.AtRest(ledger.Fold("c", rows), nil)
		require.ErrorIs(t, err, convert.ErrNotAtRest, name)
		assert.Contains(t, err.Error(), name)
	}
}
