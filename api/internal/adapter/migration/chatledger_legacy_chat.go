package migration

type ChatledgerLegacyChat struct {
	ChatID        string
	Conversations []ChatledgerLegacyConversation
	Turns         []ChatledgerLegacyTurn
	Tools         []ChatledgerLegacyTool
	Subagents     []ChatledgerLegacySubagent
	Interruptions []ChatledgerLegacyInterruption
	Choices       []ChatledgerLegacyChoice
	Prompts       []ChatledgerLegacyPrompt
	Runners       []ChatledgerLegacyRunner
	Unreadable    []string
	Partial       []string
}
