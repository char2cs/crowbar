package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type corpusWorld struct {
	projects    []legacyProject
	repos       []legacyRepository
	workspaces  []legacyWorkspace
	chats       []corpusChat
	trees       map[string]tree.Tree
	ledger      map[string][]ledger.Row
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
