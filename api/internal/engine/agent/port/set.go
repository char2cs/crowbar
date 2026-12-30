package port

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/setting"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/window"
)

type Set struct {
	Home                string
	DB                  *sql.DB
	Events              asynxModels.Store
	Snapshots           asynxModels.SnapshotStore
	Emitter             event.Emitter
	Placement           placement.Placer
	PlacementTree       placement.Tree
	PlacementOwner      placement.Owner
	PlacementFolders    placement.Folders
	ThreadFolders       placement.Threads
	OwnedFolders        placement.Owned
	ThreadOffset        thread.Offset
	FooterDeclarer      env.Footer
	Ledger              ledger.Ledger
	LedgerReader        ledger.Reader
	LedgerSweep         ledger.Sweep
	LedgerSummaries     ledger.Summaries
	LedgerOwners        ledger.Owners
	LedgerWindow        window.Trimmer
	LedgerDeadLetters   deadletter.Store
	LedgerFeed          ledger.Feed
	Operations          thread.Operations
	ParkedOperations    thread.Parked
	Terminal            terminal.Host
	TerminalScreen      terminal.ScreenReader
	Paths               env.Paths
	BinPath             env.BinPath
	HookURL             hook.URL
	Servers             env.Servers
	Blobs               blob.Store
	BlobNaming          blob.Naming
	BlobCollector       blob.Collector
	LedgerRefs          ledger.Refs
	PromptTexts         prompt.Texts
	HandoffTexts        prompt.Handoff
	HTTP                *http.Client
	ProviderPreferences ProviderPreferences
	ManifestFetch       record.Store[agent.ModelManifestFetch, string]
	PermissionDefaults  record.Store[setting.PermissionDefault, string]
	ChatTelemetry       telemetry.Chat
	ClaimCancellations  record.Store[agent.ClaimCancellation, string]
	DaemonHost          string
	CrowbarBin          string
	NoAPITransport      bool
	AnswerAfter         func(time.Duration) <-chan time.Time
	Now                 func() time.Time
}
