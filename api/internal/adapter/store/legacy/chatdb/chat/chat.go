package chat

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
)

type Chat struct {
	ChatID        string
	Conversations []dialogue.Conversation
	Turns         []turn.Turn
	Tools         []turn.Tool
	Subagents     []turn.Subagent
	Interruptions []turn.Interruption
	Choices       []dialogue.Choice
	Prompts       []dialogue.Prompt
	Runners       []dialogue.Runner
	Unreadable    []string
	Partial       []string
}
