package agent

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/permission"

	asynxModels "github.com/char2cs/asynx/models"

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
	PlacementOwner      port.PlacementOwner
	PlacementFolders    port.PlacementFolders
	ThreadFolders       port.ThreadFolders
	OwnedFolders        port.OwnedFolders
	ThreadOffset        port.ThreadOffset
	FooterDeclarer      port.FooterDeclarer
	Ledger              port.Ledger
	LedgerReader        port.LedgerReader
	LedgerSweep         port.LedgerSweep
	LedgerOwners        port.LedgerOwners
	LedgerWindow        port.LedgerWindow
	LedgerDeadLetters   port.LedgerDeadLetters
	LedgerFeed          port.LedgerFeed
	Operations          port.Operations
	ParkedOperations    port.ParkedOperations
	Terminal            port.Terminal
	TerminalScreen      port.TerminalScreen
	Paths               port.Paths
	BinPath             port.BinPath
	HookURL             port.HookURL
	Servers             port.Servers
	Blobs               port.Blobs
	BlobNaming          port.BlobNaming
	PromptTexts         port.PromptTexts
	HandoffTexts        port.HandoffTexts
	HTTP                *http.Client
	ProviderPreferences port.ProviderPreferences
	ManifestFetch       port.Store[agent.ModelManifestFetch, string]
	PermissionDefaults  port.Store[permission.PermissionDefault, string]
	ChatTelemetry       port.ChatTelemetry
	DaemonHost          string
	CrowbarBin          string
	NoAPITransport      bool
	AnswerAfter         func(time.Duration) <-chan time.Time
	Now                 func() time.Time
}
