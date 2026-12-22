package migration

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type corpusWorld struct {
	projects    []legacyProject
	repos       []legacyRepository
	workspaces  []legacyWorkspace
	chats       []corpusChat
	trees       map[string]legacyTree
	ledger      map[string][]ledgerrow.Row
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
