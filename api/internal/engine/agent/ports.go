package agent

import (
	"database/sql"
	"net/http"
	"time"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Ports struct {
	Home                string
	DB                  *sql.DB
	Events              asynxModels.Store
	Snapshots           asynxModels.SnapshotStore
	Emitter             port.Emitter
	Placement           port.Placement
	PlacementTree       port.PlacementTree
	PlacementFolders    port.PlacementFolders
	Ledger              port.Ledger
	LedgerWindow        port.LedgerWindow
	Operations          port.Operations
	TerminalScreen      port.TerminalScreen
	Paths               port.Paths
	BinPath             port.BinPath
	HookURL             port.HookURL
	Servers             port.Servers
	MCPTools            port.MCPTools
	Blobs               port.Blobs
	HTTP                *http.Client
	ProviderPreferences port.ProviderPreferences
	ManifestFetch       port.Store[domain.AgentModelManifestFetch, string]
	PermissionDefaults  port.Store[domain.AgentPermissionDefault, string]
	Now                 func() time.Time
}
