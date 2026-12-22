package draft

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/agent"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/operation"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/terminal"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type World struct {
	Projects    []legacy.Project
	Repos       []legacy.Repository
	Workspaces  []legacy.Workspace
	Chats       []Chat
	Trees       map[string]tree.Tree
	Ledger      map[string][]ledgerrow.Row
	Operations  []operation.Operation
	Reviews     []thread.ReviewThread
	Profiles    []terminal.Profile
	Sessions    []terminal.Session
	Clients     []legacy.Client
	Telemetry   []agent.ChatTelemetry
	Preferences []agent.ProviderPreference
	Absent      map[string]bool
	Files       []File
	Dirs        []string
}
