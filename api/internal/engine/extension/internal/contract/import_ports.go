package contract

import (
	"io"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type ImportPorts struct {
	Folders     FoldersPorts
	Threads     ThreadsPorts
	Operations  OperationsPorts
	Storage     StoragePorts
	Constraints ConstraintsPorts
	Decorations DecorationsPorts
	Broker      *broker.Broker
	Random      io.Reader
	Logger      *slog.Logger
	Status      LogStatus
	Handoff     *MigrationStore
	Hosts       NetimportHosts
	Settings    space.SettingReader
	Emitter     signal.Emitter
	EmitAtomic  EmitAtomic
	Schemas     EventsSchemas
	Opener      CallsOpener
	Settler     CallsSettler
	Grants      ProcessGrants
	Leases      ProcessLeases
	Allocations ProcessAllocations
	Templates   ProcessTemplates
	Directory   InteropDirectory
	Providers   InteropProviders
}
