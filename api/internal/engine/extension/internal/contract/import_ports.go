package contract

import (
	"io"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type ImportPorts struct {
	Folders     folderport.FoldersPorts
	Threads     threadport.ThreadsPorts
	Operations  OperationsPorts
	Storage     storageport.StoragePorts
	Constraints constrainthost.ConstraintsPorts
	Decorations DecorationsPorts
	Broker      broker.Broker
	Random      io.Reader
	Logger      *slog.Logger
	Status      LogStatus
	Handoff     *MigrationStore
	Hosts       NetimportHosts
	Settings    space.SettingReader
	Emitter     signal.Emitter
	EmitAtomic  EmitAtomic
	Schemas     EventsSchemas
	Opener      callhost.CallsOpener
	Settler     callhost.CallsSettler
	Grants      processgate.ProcessGrants
	Leases      processgate.ProcessLeases
	Allocations processgate.ProcessAllocations
	Templates   processgate.ProcessTemplates
	Directory   interopport.InteropDirectory
	Providers   interopport.InteropProviders
}
