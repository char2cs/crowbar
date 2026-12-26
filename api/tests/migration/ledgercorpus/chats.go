package ledgercorpus

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
)

const (
	durationMS40 = 40
	hour9        = 9
	hour10       = 10
	minute2      = 2
	minute5      = 5
	minute6      = 6
	minute7      = 7
	minute10     = 10
	minute11     = 11
	minute12     = 12
	minute13     = 13
	minute14     = 14
	minute15     = 15
	minute16     = 16
	minute20     = 20
	minute30     = 30
	minute40     = 40
	minute45     = 45
	order2       = 2
	order3       = 3
	order4       = 4
	second5      = 5
	second10     = 10
	second30     = 30
	second31     = 31
	second40     = 40
	second41     = 41
	second45     = 45
	second50     = 50
	seq2         = 2
	seq3         = 3
	seq4         = 4
	seq5         = 5
	seq6         = 6
	seq7         = 7
	seq8         = 8
	seq9         = 9
	seq10        = 10
	seq11        = 11
	seq12        = 12
	seq13        = 13
)

const (
	roleUser       = "user"
	roleAssistant  = "assistant"
	roleHarness    = "harness"
	roleNotice     = "notice"
	kindCompaction = "compaction"
	kindPermission = "permission"
	kindInferred   = "inferred"
)

func At(
	h int,
	m int,
	s int,
) time.Time {
	return time.Date(2026, 9, 1, h, m, s, 0, time.UTC)
}

func Ptr(t time.Time) *time.Time { return &t }

func ChatA() chat.Chat {
	const chatID = "chat-a"
	return chat.Chat{
		ChatID: chatID,
		Conversations: []dialogue.Conversation{
			{ChatID: chatID, ProviderID: "claude", SessionID: "S-old", FirstSeenAt: At(hour10, 0, 0), LastActiveAt: At(hour10, minute30, 0)},
			{ChatID: chatID, ProviderID: "claude", SessionID: "S-new", FirstSeenAt: At(hour10, minute40, 0), LastActiveAt: At(hour10, minute45, 0)},
		},
		Turns:         chatATurns(chatID),
		Tools:         chatATools(chatID),
		Subagents:     chatASubagents(chatID),
		Interruptions: chatAInterruptions(chatID),
		Choices:       chatAChoices(chatID),
		Prompts:       chatAPrompts(),
	}
}

func chatATurns(
	chatID string,
) (
	turns []turn.Turn,
) {
	said := func(
		id string,
		role string,
		seq int64,
		order int64,
		start time.Time,
		end *time.Time,
		text string,
	) turn.Turn {
		return turn.Turn{
			ID: id, ChatID: chatID, Role: role, ProviderID: "claude", RunnerID: "run-1", SessionID: "S-old",
			Text: text, Seq: seq, DisplayOrder: order, StartedAt: start, EndedAt: end,
		}
	}
	turns = []turn.Turn{
		said("req-1", roleUser, 1, 1, At(hour10, 1, 0), nil, "first prompt"),
		said("msg-1", roleAssistant, seq3, 1, At(hour10, minute2, 0), Ptr(At(hour10, minute2, second30)), "first answer"),
		said("u-2", roleUser, seq4, order2, At(hour10, minute5, 0), nil, "typed in the CLI"),
		said("msg-2", roleAssistant, seq7, order2, At(hour10, minute6, 0), Ptr(At(hour10, minute6, second30)), "second answer"),
		said("u-3", roleUser, seq9, order3, At(hour10, minute12, 0), nil, "third prompt"),
		said("msg-3", roleAssistant, seq11, order3, At(hour10, minute14, 0), Ptr(At(hour10, minute14, second30)), "third answer"),
		said("h-1", roleHarness, seq12, order4, At(hour10, minute15, 0), nil, "harness note"),
		said("n-1", roleNotice, seq13, order4, At(hour10, minute16, 0), nil, "usage limit reached"),
	}
	turns[1].Effort, turns[1].Plan = "high", `[{"text":"look","status":"completed"}]`
	return turns
}

func chatATools(
	chatID string,
) []turn.Tool {
	return []turn.Tool{
		{
			ID: "t-1", TurnID: "open-chat-a-run-1", ChatID: chatID, Name: "Read", Kind: "read", Seq: seq2,
			Locations: `[{"path":"/w/a.go","line":3}]`, RequestRef: "req/t-1", ResultRef: "res/t-1",
			Status: "ok", DurationMS: durationMS40, StartedAt: At(hour10, 1, second30), EndedAt: Ptr(At(hour10, 1, second31)),
		},
		{
			ID: "t-2", ChatID: chatID, Name: "Bash", Kind: "execute", SubagentID: "sa-1", Seq: seq6,
			RequestRef: "req/t-2", ResultRef: "res/t-2", Status: "error", Error: "exit 1",
			StartedAt: At(hour10, minute5, second40), EndedAt: Ptr(At(hour10, minute5, second41)),
		},
	}
}

func chatASubagents(
	chatID string,
) []turn.Subagent {
	return []turn.Subagent{
		{
			ID: "sa-1", TurnID: "msg-2", ChatID: chatID, AgentType: "explore", Seq: seq5,
			Messages: `[{"text":"looking"},{"text":"found it"}]`, StartedAt: At(hour10, minute5, second30), EndedAt: Ptr(At(hour10, minute5, second50)),
		},
		{ID: "sa-2", TurnID: "msg-3", ChatID: chatID, AgentType: "general", Seq: seq10, StartedAt: At(hour10, minute13, 0)},
	}
}

func chatAInterruptions(
	chatID string,
) []turn.Interruption {
	return []turn.Interruption{
		{ID: "i-2", TurnID: "msg-1", ChatID: chatID, Kind: kindPermission, Seq: seq2, DisplayOrder: 1, At: At(hour10, 1, second40)},
		{
			ID: "i-1", TurnID: "msg-2", ChatID: chatID, Kind: kindCompaction, Seq: seq8, DisplayOrder: order2,
			At: At(hour10, minute7, 0), ResolvedAt: Ptr(At(hour10, minute7, second10)),
		},
	}
}

func chatAChoices(
	chatID string,
) []dialogue.Choice {
	return []dialogue.Choice{
		{
			ID: "ch-1", TurnID: "msg-1", ChatID: chatID, Kind: "tool_permission", ToolID: "t-1", ToolName: "Read",
			Title: "Allow Read?", Options: `[{"id":"allow","kind":"allow","label":"Allow"}]`, Seq: seq2,
			At: At(hour10, 1, second40), ResolvedAt: Ptr(At(hour10, 1, second45)), Resolution: "answered", AnsweredOptionIDs: `["allow"]`,
		},
	}
}

func chatAPrompts() []dialogue.Prompt {
	return []dialogue.Prompt{
		{RequestID: "req-1", Text: "first prompt", State: "accepted", ProviderID: "claude", CreatedAt: At(hour10, 0, second50), UpdatedAt: At(hour10, 1, 0)},
		{RequestID: "req-9", Text: "lost prompt", State: "uncertain", ProviderID: "claude", CreatedAt: At(hour10, minute20, 0), UpdatedAt: At(hour10, minute20, second5)},
	}
}

func ChatB() chat.Chat {
	const p, chatID = "codex", "chat-b"
	return chat.Chat{
		ChatID: chatID,
		Conversations: []dialogue.Conversation{
			{ChatID: chatID, ProviderID: p, SessionID: "S-b", FirstSeenAt: At(hour9, 0, 0), LastActiveAt: At(hour9, minute30, 0)},
		},
		Turns: []turn.Turn{
			{ID: "u-b1", ChatID: chatID, Role: roleUser, ProviderID: p, RunnerID: "run-b", Text: "hi", Seq: 1, DisplayOrder: 1, StartedAt: At(hour9, 1, 0)},
			{
				ID: "msg-b1", ChatID: chatID, Role: roleAssistant, ProviderID: p, RunnerID: "run-b", Text: "hello", Seq: seq2, DisplayOrder: 1,
				StartedAt: At(hour9, minute2, 0), EndedAt: Ptr(At(hour9, minute2, second5)),
			},
			{ID: "u-b2", ChatID: chatID, Role: roleUser, ProviderID: p, RunnerID: "run-b", Text: "and then", Seq: seq3, DisplayOrder: order2, StartedAt: At(hour9, minute10, 0)},
		},
		Interruptions: []turn.Interruption{
			{ID: "i-b1", TurnID: "open-chat-b-run-b", ChatID: chatID, Kind: kindInferred, Seq: seq4, DisplayOrder: order2, At: At(hour9, minute11, 0)},
		},
	}
}
