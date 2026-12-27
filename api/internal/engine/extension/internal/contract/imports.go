package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/confighost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/filesystemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/networkhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/spacehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wasihost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func (h *hub) Imports(
	owner extension.ID,
	ports ImportPorts,
) (
	host wit.Imports,
) {
	gate := processgate.NewGate(owner, ports.Grants, ports.Leases, ports.Denied)
	roots := processgate.NewRoots(owner, ports.Allocations)
	states := callstate.NewCallStates()
	return wit.Imports{
		WallClock:   wasihost.NewWallClock(h.clock),
		Random:      wasihost.NewRandom(ports.Random),
		Calls:       callhost.New(owner, ports.Opener, ports.Settler),
		Constraints: constrainthost.New(owner, constraintPorts(ports)),
		Decorations: decorationhost.New(owner, decorationPorts(ports)),
		Events:      eventhost.New(owner, ports.Declared, ports.Emitter, ports.EmitAtomic, ports.Errands, h.clock),
		Folders:     folderhost.New(owner, folderPorts(ports, states)),
		Fs:          filesystemhost.New(gate, roots, ports.Broker),
		Interop:     interop.New(owner, ports.Directory, ports.Grants, ports.Providers, states, ports.Denied),
		Log:         loghost.New(owner, ports.Logger, h.clock, ports.Status),
		Migration:   migrationhost.New(owner, ports.Handoff),
		Net:         networkhost.New(owner, gate, ports.Hosts, ports.Broker),
		Operations:  operationhost.New(owner, operationPorts(ports, states)),
		Process:     processhost.New(owner, gate, roots, ports.Templates, ports.Broker, states),
		Secret:      confighost.NewSecret(owner, gate, ports.Broker),
		Settings:    confighost.NewSettings(owner, ports.Settings),
		Spaces:      spacehost.New(ports.Folders.Spaces),
		Storage:     storagehost.New(owner, ports.Storage),
		Threads:     threadhost.New(owner, gate, threadPorts(ports, states)),
	}
}

func constraintPorts(
	ports ImportPorts,
) (
	wired constraintport.ConstraintsPorts,
) {
	wired = ports.Constraints
	wired.Folders = ports.Folders.Lister
	return wired
}

func decorationPorts(
	ports ImportPorts,
) (
	wired decorationhost.DecorationsPorts,
) {
	wired = ports.Decorations
	wired.Folders = ports.Folders.Lister
	wired.Threads = ports.Folders.Threads
	return wired
}

func folderPorts(
	ports ImportPorts,
	states callstate.States,
) (
	wired folderport.FoldersPorts,
) {
	wired = ports.Folders
	wired.Call = states
	wired.Creations = states
	return wired
}

func operationPorts(
	ports ImportPorts,
	states callstate.States,
) (
	wired operationport.OperationsPorts,
) {
	wired = ports.Operations
	wired.Call = states
	return wired
}

func threadPorts(
	ports ImportPorts,
	states callstate.States,
) (
	wired threadport.ThreadsPorts,
) {
	wired = ports.Threads
	wired.Lister = ports.Folders.Lister
	wired.Reader = ports.Folders.Threads
	wired.Mover = ports.Folders.Mover
	wired.Call = states
	wired.Creations = states
	wired.Handoffs = migrationhost.NewNames(ports.Handoff)
	return wired
}
