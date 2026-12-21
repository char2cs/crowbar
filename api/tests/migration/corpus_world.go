package migration

import (
	modelledger "github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type corpusWorld struct {
	projects    []legacyProject
	repos       []legacyRepository
	workspaces  []legacyWorkspace
	chats       []corpusChat
	trees       map[string]legacyTree
	ledger      map[string][]modelledger.Row
	operations  []legacyOperation
	reviews     []legacyReviewThread
	profiles    []legacyTerminalProfile
	sessions    []legacyTerminalSession
	clients     []legacyClient
	telemetry   []legacyAgentChatTelemetry
	preferences []legacyAgentProviderPreference
	absent      map[string]bool
	files       []corpusFile
	dirs        []string
}
