package contract

import (
	"io"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/networkhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type ImportPorts struct {
	Folders     folderport.FoldersPorts
	Threads     threadport.ThreadsPorts
	Operations  operationhost.OperationsPorts
	Storage     storageport.StoragePorts
	Constraints constrainthost.ConstraintsPorts
	Decorations decorationhost.DecorationsPorts
	Broker      broker.Broker
	Random      io.Reader
	Logger      *slog.Logger
	Status      loghost.LogStatus
	Handoff     *migrationhost.MigrationStore
	Hosts       networkhost.NetimportHosts
	Settings    space.SettingReader
	Emitter     signal.Emitter
	EmitAtomic  eventhost.EmitAtomic
	Schemas     eventhost.EventsSchemas
	Opener      callhost.CallsOpener
	Settler     callhost.CallsSettler
	Grants      processgate.ProcessGrants
	Leases      processgate.ProcessLeases
	Allocations processgate.ProcessAllocations
	Templates   processgate.ProcessTemplates
	Directory   interopport.InteropDirectory
	Providers   interopport.InteropProviders
}
