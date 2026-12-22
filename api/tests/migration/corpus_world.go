package migration

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/agent"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/operation"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/terminal"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type corpusWorld struct {
	projects    []legacy.Project
	repos       []legacy.Repository
	workspaces  []legacy.Workspace
	chats       []corpusChat
	trees       map[string]tree.Tree
	ledger      map[string][]ledgerrow.Row
	operations  []operation.Operation
	reviews     []thread.ReviewThread
	profiles    []terminal.Profile
	sessions    []terminal.Session
	clients     []legacy.Client
	telemetry   []agent.ChatTelemetry
	preferences []agent.ProviderPreference
	absent      map[string]bool
	files       []corpusFile
	dirs        []string
}
