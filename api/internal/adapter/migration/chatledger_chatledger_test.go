package migration

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func at(
	h int,
	m int,
	s int,
) time.Time {
	return time.Date(2026, 9, 1, h, m, s, 0, time.UTC)
}

func ptr(t time.Time) *time.Time { return &t }

func chatA() ChatledgerLegacyChat {
	const p, run, chat = "claude", "run-1", "chat-a"
	turn := func(
		id string,
		role string,
		seq int64,
		order int64,
		start time.Time,
		end *time.Time,
		text string,
	) ChatledgerLegacyTurn {
		return ChatledgerLegacyTurn{
			ID: id, ChatID: chat, Role: role, ProviderID: p, RunnerID: run, SessionID: "S-old",
			Text: text, Seq: seq, DisplayOrder: order, StartedAt: start, EndedAt: end,
		}
	}
	turns := []ChatledgerLegacyTurn{
		turn("req-1", roleUser, 1, 1, at(10, 1, 0), nil, "first prompt"),
		turn("msg-1", roleAssistant, 3, 1, at(10, 2, 0), ptr(at(10, 2, 30)), "first answer"),
		turn("u-2", roleUser, 4, 2, at(10, 5, 0), nil, "typed in the CLI"),
		turn("msg-2", roleAssistant, 7, 2, at(10, 6, 0), ptr(at(10, 6, 30)), "second answer"),
		turn("u-3", roleUser, 9, 3, at(10, 12, 0), nil, "third prompt"),
		turn("msg-3", roleAssistant, 11, 3, at(10, 14, 0), ptr(at(10, 14, 30)), "third answer"),
		turn("h-1", roleHarness, 12, 4, at(10, 15, 0), nil, "harness note"),
		turn("n-1", roleNotice, 13, 4, at(10, 16, 0), nil, "usage limit reached"),
	}
	turns[1].Effort, turns[1].Plan = "high", `[{"text":"look","status":"completed"}]`
	return ChatledgerLegacyChat{
		ChatID: chat,
		Conversations: []ChatledgerLegacyConversation{
			{ChatID: chat, ProviderID: p, SessionID: "S-old", FirstSeenAt: at(10, 0, 0), LastActiveAt: at(10, 30, 0)},
			{ChatID: chat, ProviderID: p, SessionID: "S-new", FirstSeenAt: at(10, 40, 0), LastActiveAt: at(10, 45, 0)},
		},
		Turns: turns,
		Tools: []ChatledgerLegacyTool{
			{
				ID: "t-1", TurnID: "open-chat-a-run-1", ChatID: chat, Name: "Read", Kind: "read", Seq: 2,
				Locations: `[{"path":"/w/a.go","line":3}]`, RequestRef: "req/t-1", ResultRef: "res/t-1",
				Status: "ok", DurationMS: 40, StartedAt: at(10, 1, 30), EndedAt: ptr(at(10, 1, 31)),
			},
			{
				ID: "t-2", ChatID: chat, Name: "Bash", Kind: "execute", SubagentID: "sa-1", Seq: 6,
				RequestRef: "req/t-2", ResultRef: "res/t-2", Status: "error", Error: "exit 1",
				StartedAt: at(10, 5, 40), EndedAt: ptr(at(10, 5, 41)),
			},
		},
		Subagents: []ChatledgerLegacySubagent{
			{
				ID: "sa-1", TurnID: "msg-2", ChatID: chat, AgentType: "explore", Seq: 5,
				Messages: `[{"text":"looking"},{"text":"found it"}]`, StartedAt: at(10, 5, 30), EndedAt: ptr(at(10, 5, 50)),
			},
			{ID: "sa-2", TurnID: "msg-3", ChatID: chat, AgentType: "general", Seq: 10, StartedAt: at(10, 13, 0)},
		},
		Interruptions: []ChatledgerLegacyInterruption{
			{ID: "i-2", TurnID: "msg-1", ChatID: chat, Kind: kindPermission, Seq: 2, DisplayOrder: 1, At: at(10, 1, 40)},
			{
				ID: "i-1", TurnID: "msg-2", ChatID: chat, Kind: kindCompaction, Seq: 8, DisplayOrder: 2,
				At: at(10, 7, 0), ResolvedAt: ptr(at(10, 7, 10)),
			},
		},
		Choices: []ChatledgerLegacyChoice{
			{
				ID: "ch-1", TurnID: "msg-1", ChatID: chat, Kind: "tool_permission", ToolID: "t-1", ToolName: "Read",
				Title: "Allow Read?", Options: `[{"id":"allow","kind":"allow","label":"Allow"}]`, Seq: 2,
				At: at(10, 1, 40), ResolvedAt: ptr(at(10, 1, 45)), Resolution: "answered", AnsweredOptionIDs: `["allow"]`,
			},
		},
		Prompts: []ChatledgerLegacyPrompt{
			{RequestID: "req-1", Text: "first prompt", State: "accepted", ProviderID: p, CreatedAt: at(10, 0, 50), UpdatedAt: at(10, 1, 0)},
			{RequestID: "req-9", Text: "lost prompt", State: "uncertain", ProviderID: p, CreatedAt: at(10, 20, 0), UpdatedAt: at(10, 20, 5)},
		},
	}
}

func chatB() ChatledgerLegacyChat {
	const p, chat = "codex", "chat-b"
	return ChatledgerLegacyChat{
		ChatID: chat,
		Conversations: []ChatledgerLegacyConversation{
			{ChatID: chat, ProviderID: p, SessionID: "S-b", FirstSeenAt: at(9, 0, 0), LastActiveAt: at(9, 30, 0)},
		},
		Turns: []ChatledgerLegacyTurn{
			{ID: "u-b1", ChatID: chat, Role: roleUser, ProviderID: p, RunnerID: "run-b", Text: "hi", Seq: 1, DisplayOrder: 1, StartedAt: at(9, 1, 0)},
			{
				ID: "msg-b1", ChatID: chat, Role: roleAssistant, ProviderID: p, RunnerID: "run-b", Text: "hello", Seq: 2, DisplayOrder: 1,
				StartedAt: at(9, 2, 0), EndedAt: ptr(at(9, 2, 5)),
			},
			{ID: "u-b2", ChatID: chat, Role: roleUser, ProviderID: p, RunnerID: "run-b", Text: "and then", Seq: 3, DisplayOrder: 2, StartedAt: at(9, 10, 0)},
		},
		Interruptions: []ChatledgerLegacyInterruption{
			{ID: "i-b1", TurnID: "open-chat-b-run-b", ChatID: chat, Kind: kindInferred, Seq: 4, DisplayOrder: 2, At: at(9, 11, 0)},
		},
	}
}

func nobody(
	string,
	string,
) (
	string,
	bool,
) {
	return "", false
}

func convert(
	t *testing.T,
	in ChatledgerLegacyChat,
	owner ChatledgerOwner,
) ChatledgerResult {
	t.Helper()
	res, err := ConvertChat(in, owner)
	require.NoError(t, err)
	return res
}

func fold(res ChatledgerResult) ledger.State { return ledger.Fold(res.Rows[0].ChatID, res.Rows) }

func rowsOf(
	res ChatledgerResult,
	kind ledger.Kind,
) (
	out []ledger.Row,
) {
	for _, r := range res.Rows {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out
}

func body[B any](
	t *testing.T,
	r ledger.Row,
) (
	b B,
) {
	t.Helper()
	b, err := ledger.DecodeBody[B](r)
	require.NoError(t, err)
	return b
}

func bodies[B any](
	t *testing.T,
	res ChatledgerResult,
	kind ledger.Kind,
) (
	out []B,
) {
	t.Helper()
	for _, r := range rowsOf(res, kind) {
		out = append(out, body[B](t, r))
	}
	return out
}

func TestConvertChat_IsDeterministic(t *testing.T) {
	for _, in := range []ChatledgerLegacyChat{chatA(), chatB()} {
		first, second := convert(t, in, nobody), convert(t, in, nobody)

		assert.True(t, reflect.DeepEqual(first, second), in.ChatID)
	}
	assert.Equal(t, turnID("chat-a", "req-1"), rowsOf(convert(t, chatA(), nobody), ledger.KindTurnStarted)[0].TurnID,
		"a turn's id derives from its chat and legacy id alone")
}

func convertedByVersion(version int) string {
	return map[int]string{
		2: "b0f1aac332a62331031fb2d760353eea45ed5714e5a88de5c5b85243727f0bb7",
		3: "4c6559e36a2f6ddbdf4fc0cd4fb90348b489f74879731102cc5ef474e5113a29",
		4: "04fce162792b6a427ac30d503b62e9a4836bf4b6212b75eeef2bf54e9de1c6f2",
		5: "62494e5a9e60706b85a267732f1bed15522aacf84453aef24c084b9ebd205f17",
		6: "5650bc629f355686af0f895618392ea14b80d93ced96aed65ff11c49c7cadd97",
	}[version]
}

func TestConvertChat_AChangedConversionRaisesTheConverterVersion(t *testing.T) {
	damaged := chatA()
	damaged.Unreadable = []string{"agent_turns u-9: seq \"x\": not an integer"}
	damaged.Tools[0].Locations, damaged.Subagents[0].Messages, damaged.Turns[1].Plan = "{", "{", "{"
	damaged.Choices[0].Options, damaged.Choices[0].AnsweredOptionIDs = "{", "{"
	damaged.Turns = append(damaged.Turns, ChatledgerLegacyTurn{ID: "x-1", ChatID: "chat-a", Role: "robot", StartedAt: at(10, 50, 0)})
	damaged.Interruptions = append(damaged.Interruptions, ChatledgerLegacyInterruption{ID: "i-9", ChatID: "chat-a", Kind: "weather"})
	damaged.Prompts = append(damaged.Prompts, ChatledgerLegacyPrompt{RequestID: "req-q", State: "queued"}, ChatledgerLegacyPrompt{RequestID: "u-2", State: "accepted"})
	damaged.Conversations = append(damaged.Conversations, ChatledgerLegacyConversation{ChatID: "chat-a", ProviderID: "claude", FirstSeenAt: at(10, 55, 0)})
	sum := sha256.New()
	for _, in := range []ChatledgerLegacyChat{chatA(), chatB(), damaged} {
		raw, err := json.Marshal(convert(t, in, nobody))
		require.NoError(t, err)
		sum.Write(raw)
	}
	_, err := ConvertChat(ChatledgerLegacyChat{ChatID: "chat-z", Unreadable: []string{"prompt bad.json: unreadable"}}, nobody)
	sum.Write([]byte(err.Error()))

	assert.Equal(t, convertedByVersion(converterVersion), hex.EncodeToString(sum.Sum(nil)))
}

func TestConvertChat_FoldsToARestingChat(t *testing.T) {
	for _, in := range []ChatledgerLegacyChat{chatA(), chatB()} {
		res := convert(t, in, nobody)
		st := foldChecked(t, in.ChatID, res)

		assert.False(t, st.HasOpenWork(), in.ChatID)
		assert.NoError(t, AtRest(st, nil))
	}
}

func foldChecked(
	t *testing.T,
	chatID string,
	res ChatledgerResult,
) (
	st ledger.State,
) {
	t.Helper()
	st = ledger.State{ChatID: chatID}
	for i, r := range res.Rows {
		assert.Equal(t, int64(i+1), r.Seq)
		assert.Equal(t, chatID, r.ChatID)
		require.NoError(t, ledger.Check(st, r))
		assert.True(t, i == 0 || !r.At.Before(res.Rows[i-1].At), "rows are in time order")
		st.Apply(r)
	}
	return st
}

func TestConvertChat_TurnsBecomePromptTextAndAnEnd(t *testing.T) {
	res := convert(t, chatA(), nobody)

	messages := bodies[ledger.UserMessage](t, res, ledger.KindUserMessage)
	require.GreaterOrEqual(t, len(messages), 3)
	assert.Equal(t, ledger.UserMessage{RequestID: "req-1", Text: "first prompt", Origin: ledger.OriginCrowbar}, messages[0],
		"a prompt the journal holds is Crowbar's")
	assert.Equal(t, ledger.UserMessage{Text: "typed in the CLI", Origin: ledger.OriginProvider}, messages[1])
	assert.Equal(t, "req-1", bodies[ledger.TurnStarted](t, res, ledger.KindTurnStarted)[0].RequestID, "its turn delivers it")
	texts := bodies[ledger.AssistantText](t, res, ledger.KindAssistantText)
	assert.Equal(t, ledger.AssistantText{MessageID: "msg-1", Index: ledger.IndexComplete, Final: true, Text: "first answer"}, texts[0])
	ends := bodies[ledger.TurnEnded](t, res, ledger.KindTurnEnded)
	assert.Equal(t, ledger.TurnEnded{Status: "done", RunnerID: "run-1", Effort: "high"}, ends[0])
	assert.Equal(t, []ledger.PlanItem{{Text: "look", Status: "completed"}}, fold(res).Plan(), "the plan is the turn's own")
}

func TestConvertChat_AReplyWithNoEndIsInterrupted(t *testing.T) {
	in := chatA()
	in.Turns[3].EndedAt = nil

	res := convert(t, in, nobody)

	ends := bodies[ledger.TurnEnded](t, res, ledger.KindTurnEnded)
	assert.Equal(t, ledger.TurnEnded{Status: "interrupted", Reason: ledger.ReasonDaemonRestart, RunnerID: "run-1"}, ends[1])
	assert.NoError(t, AtRest(fold(res), nil))
}
