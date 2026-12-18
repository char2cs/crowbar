package contract

import (
	"io"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/networkhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/processhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type ImportPorts struct {
	Folders     folderport.Ports
	Threads     threadport.Ports
	Operations  operationhost.Ports
	Storage     storagehost.Ports
	Constraints constrainthost.Ports
	Decorations decorationhost.Ports
	Broker      *broker.Broker
	Random      io.Reader
	Logger      *slog.Logger
	Status      loghost.Status
	Handoff     *migrationhost.Store
	Hosts       networkhost.Hosts
	Settings    port.SettingReader
	Emitter     port.Emitter
	EmitAtomic  eventhost.EmitAtomic
	Schemas     eventhost.Schemas
	Opener      callhost.Opener
	Settler     callhost.Settler
	Grants      gate.Grants
	Leases      gate.Leases
	Allocations boundary.Allocations
	Templates   processhost.Templates
	Directory   interopport.Directory
	Providers   interopport.Providers
}
