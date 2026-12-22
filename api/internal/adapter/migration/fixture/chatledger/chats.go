package fixture

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert/group"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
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
			{ChatID: chatID, ProviderID: "claude", SessionID: "S-old", FirstSeenAt: At(10, 0, 0), LastActiveAt: At(10, 30, 0)},
			{ChatID: chatID, ProviderID: "claude", SessionID: "S-new", FirstSeenAt: At(10, 40, 0), LastActiveAt: At(10, 45, 0)},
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
) []turn.Turn {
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
	turns := []turn.Turn{
		said("req-1", convert.RoleUser, 1, 1, At(10, 1, 0), nil, "first prompt"),
		said("msg-1", convert.RoleAssistant, 3, 1, At(10, 2, 0), Ptr(At(10, 2, 30)), "first answer"),
		said("u-2", convert.RoleUser, 4, 2, At(10, 5, 0), nil, "typed in the CLI"),
		said("msg-2", convert.RoleAssistant, 7, 2, At(10, 6, 0), Ptr(At(10, 6, 30)), "second answer"),
		said("u-3", convert.RoleUser, 9, 3, At(10, 12, 0), nil, "third prompt"),
		said("msg-3", convert.RoleAssistant, 11, 3, At(10, 14, 0), Ptr(At(10, 14, 30)), "third answer"),
		said("h-1", convert.RoleHarness, 12, 4, At(10, 15, 0), nil, "harness note"),
		said("n-1", convert.RoleNotice, 13, 4, At(10, 16, 0), nil, "usage limit reached"),
	}
	turns[1].Effort, turns[1].Plan = "high", `[{"text":"look","status":"completed"}]`
	return turns
}

func chatATools(
	chatID string,
) []turn.Tool {
	return []turn.Tool{
		{
			ID: "t-1", TurnID: "open-chat-a-run-1", ChatID: chatID, Name: "Read", Kind: "read", Seq: 2,
			Locations: `[{"path":"/w/a.go","line":3}]`, RequestRef: "req/t-1", ResultRef: "res/t-1",
			Status: "ok", DurationMS: 40, StartedAt: At(10, 1, 30), EndedAt: Ptr(At(10, 1, 31)),
		},
		{
			ID: "t-2", ChatID: chatID, Name: "Bash", Kind: "execute", SubagentID: "sa-1", Seq: 6,
			RequestRef: "req/t-2", ResultRef: "res/t-2", Status: "error", Error: "exit 1",
			StartedAt: At(10, 5, 40), EndedAt: Ptr(At(10, 5, 41)),
		},
	}
}

func chatASubagents(
	chatID string,
) []turn.Subagent {
	return []turn.Subagent{
		{
			ID: "sa-1", TurnID: "msg-2", ChatID: chatID, AgentType: "explore", Seq: 5,
			Messages: `[{"text":"looking"},{"text":"found it"}]`, StartedAt: At(10, 5, 30), EndedAt: Ptr(At(10, 5, 50)),
		},
		{ID: "sa-2", TurnID: "msg-3", ChatID: chatID, AgentType: "general", Seq: 10, StartedAt: At(10, 13, 0)},
	}
}

func chatAInterruptions(
	chatID string,
) []turn.Interruption {
	return []turn.Interruption{
		{ID: "i-2", TurnID: "msg-1", ChatID: chatID, Kind: convert.KindPermission, Seq: 2, DisplayOrder: 1, At: At(10, 1, 40)},
		{
			ID: "i-1", TurnID: "msg-2", ChatID: chatID, Kind: convert.KindCompaction, Seq: 8, DisplayOrder: 2,
			At: At(10, 7, 0), ResolvedAt: Ptr(At(10, 7, 10)),
		},
	}
}

func chatAChoices(
	chatID string,
) []dialogue.Choice {
	return []dialogue.Choice{
		{
			ID: "ch-1", TurnID: "msg-1", ChatID: chatID, Kind: "tool_permission", ToolID: "t-1", ToolName: "Read",
			Title: "Allow Read?", Options: `[{"id":"allow","kind":"allow","label":"Allow"}]`, Seq: 2,
			At: At(10, 1, 40), ResolvedAt: Ptr(At(10, 1, 45)), Resolution: "answered", AnsweredOptionIDs: `["allow"]`,
		},
	}
}

func chatAPrompts() []dialogue.Prompt {
	return []dialogue.Prompt{
		{RequestID: "req-1", Text: "first prompt", State: "accepted", ProviderID: "claude", CreatedAt: At(10, 0, 50), UpdatedAt: At(10, 1, 0)},
		{RequestID: "req-9", Text: "lost prompt", State: "uncertain", ProviderID: "claude", CreatedAt: At(10, 20, 0), UpdatedAt: At(10, 20, 5)},
	}
}

func ChatB() chat.Chat {
	const p, chatID = "codex", "chat-b"
	return chat.Chat{
		ChatID: chatID,
		Conversations: []dialogue.Conversation{
			{ChatID: chatID, ProviderID: p, SessionID: "S-b", FirstSeenAt: At(9, 0, 0), LastActiveAt: At(9, 30, 0)},
		},
		Turns: []turn.Turn{
			{ID: "u-b1", ChatID: chatID, Role: convert.RoleUser, ProviderID: p, RunnerID: "run-b", Text: "hi", Seq: 1, DisplayOrder: 1, StartedAt: At(9, 1, 0)},
			{
				ID: "msg-b1", ChatID: chatID, Role: convert.RoleAssistant, ProviderID: p, RunnerID: "run-b", Text: "hello", Seq: 2, DisplayOrder: 1,
				StartedAt: At(9, 2, 0), EndedAt: Ptr(At(9, 2, 5)),
			},
			{ID: "u-b2", ChatID: chatID, Role: convert.RoleUser, ProviderID: p, RunnerID: "run-b", Text: "and then", Seq: 3, DisplayOrder: 2, StartedAt: At(9, 10, 0)},
		},
		Interruptions: []turn.Interruption{
			{ID: "i-b1", TurnID: "open-chat-b-run-b", ChatID: chatID, Kind: group.KindInferred, Seq: 4, DisplayOrder: 2, At: At(9, 11, 0)},
		},
	}
}
