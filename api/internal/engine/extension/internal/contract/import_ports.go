package contract

import (
	"io"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/networkhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type ImportPorts struct {
	Folders     folderport.FoldersPorts
	Threads     threadport.ThreadsPorts
	Operations  operationport.OperationsPorts
	Storage     storageport.StoragePorts
	Constraints constraintport.ConstraintsPorts
	Decorations decorationhost.DecorationsPorts
	Broker      broker.Broker
	Random      io.Reader
	Logger      *slog.Logger
	Status      logstatus.Status
	Handoff     migrationhost.HandoffStore
	Hosts       networkhost.NetimportHosts
	Settings    space.SettingReader
	Emitter     signal.Emitter
	EmitAtomic  eventhost.EmitAtomic
	Declared    eventhost.EventsDeclared
	Errands     courier.Sender
	Opener      callhost.CallsOpener
	Settler     callhost.CallsSettler
	Grants      processport.ProcessGrants
	Leases      processport.ProcessLeases
	Allocations processport.ProcessAllocations
	Templates   processport.ProcessTemplates
	Denied      func(id extension.ID)
	Directory   interopport.InteropDirectory
	Providers   interopport.InteropProviders
}
