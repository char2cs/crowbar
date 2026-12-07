package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type corpusWorld struct {
	projects    []domain.Project
	repos       []domain.Repository
	workspaces  []domain.Workspace
	chats       []corpusChat
	trees       map[string]tree.Tree
	ledger      map[string][]ledger.Row
	operations  []domain.Operation
	reviews     []domain.ReviewThread
	profiles    []domain.TerminalProfile
	sessions    []domain.TerminalSession
	clients     []domain.Client
	telemetry   []domain.AgentChatTelemetry
	preferences []domain.AgentProviderPreference
	absent      map[string]bool
	files       []corpusFile
	dirs        []string
}
