package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/consumerhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/filesystemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/networkhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/processhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/randomhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/secrethost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/settinghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/spacehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/wallclockhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func (c *Contract) Imports(
	owner domain.ExtensionID,
	ports ImportPorts,
) (
	host runtime.Host,
) {
	gate := gate.New(owner, ports.Grants, ports.Leases)
	roots := boundary.New(owner, ports.Allocations)
	states := callstate.NewStates()
	interop := interop.New(c, ports.Directory, ports.Grants, ports.Providers)
	return runtime.Host{
		WallClock:   wallclockhost.New(c.clock),
		Random:      randomhost.New(ports.Random),
		Calls:       callhost.New(owner, ports.Opener, ports.Settler),
		Constraints: constrainthost.New(owner, constraintPorts(ports)),
		Decorations: decorationhost.New(owner, decorationPorts(ports)),
		Events:      eventhost.New(owner, ports.Schemas, ports.Emitter, ports.EmitAtomic, c.clock),
		Folders:     folderhost.New(owner, folderPorts(ports, states)),
		Fs:          filesystemhost.New(gate, roots, ports.Broker),
		Interop:     consumerhost.New(owner, interop, states),
		Log:         loghost.New(owner, ports.Logger, c.clock, ports.Status),
		Migration:   migrationhost.New(owner, ports.Handoff),
		Net:         networkhost.New(owner, gate, ports.Hosts, ports.Broker),
		Operations:  operationhost.New(owner, operationPorts(ports, states)),
		Process:     processhost.New(owner, gate, roots, ports.Templates, ports.Broker),
		Secret:      secrethost.New(owner, gate, ports.Broker),
		Settings:    settinghost.New(owner, ports.Settings),
		Spaces:      spacehost.New(ports.Folders.Spaces),
		Storage:     storagehost.New(owner, ports.Storage),
		Threads:     threadhost.New(owner, gate, threadPorts(ports, states)),
	}
}

func constraintPorts(
	ports ImportPorts,
) (
	wired constrainthost.Ports,
) {
	wired = ports.Constraints
	wired.Folders = ports.Folders.Lister
	return wired
}

func decorationPorts(
	ports ImportPorts,
) (
	wired decorationhost.Ports,
) {
	wired = ports.Decorations
	wired.Folders = ports.Folders.Lister
	return wired
}

func folderPorts(
	ports ImportPorts,
	states *callstate.States,
) (
	wired folderport.Ports,
) {
	wired = ports.Folders
	wired.Call = states
	wired.Creations = states
	return wired
}

func operationPorts(
	ports ImportPorts,
	states *callstate.States,
) (
	wired operationhost.Ports,
) {
	wired = ports.Operations
	wired.Call = states
	return wired
}

func threadPorts(
	ports ImportPorts,
	states *callstate.States,
) (
	wired threadport.Ports,
) {
	wired = ports.Threads
	wired.Lister = ports.Folders.Lister
	wired.Reader = ports.Folders.Threads
	wired.Mover = ports.Folders.Mover
	wired.Call = states
	wired.Creations = states
	wired.Handoffs = migrationhost.NewHandoffNames(ports.Handoff)
	return wired
}
