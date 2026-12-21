package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func (c *Contract) Imports(
	owner extension.ID,
	ports ImportPorts,
) (
	host wit.Imports,
) {
	gate := processgate.NewProcessGate(owner, ports.Grants, ports.Leases)
	roots := processgate.NewProcessRoots(owner, ports.Allocations)
	states := callstate.NewCallStates()
	interop := NewInterop(c, ports.Directory, ports.Grants, ports.Providers)
	return wit.Imports{
		WallClock:   NewWallClockImport(c.clock),
		Random:      NewRandomImport(ports.Random),
		Calls:       NewCalls(owner, ports.Opener, ports.Settler),
		Constraints: constrainthost.NewConstraints(owner, constraintPorts(ports)),
		Decorations: NewDecorations(owner, decorationPorts(ports)),
		Events:      NewEvents(owner, ports.Schemas, ports.Emitter, ports.EmitAtomic, c.clock),
		Folders:     NewFolders(owner, folderPorts(ports, states)),
		Fs:          NewFsimport(gate, roots, ports.Broker),
		Interop:     NewInteropImport(owner, interop, states),
		Log:         NewLog(owner, ports.Logger, c.clock, ports.Status),
		Migration:   NewMigration(owner, ports.Handoff),
		Net:         NewNetimport(owner, gate, ports.Hosts, ports.Broker),
		Operations:  NewOperations(owner, operationPorts(ports, states)),
		Process:     processhost.NewProcessImport(owner, gate, roots, ports.Templates, ports.Broker),
		Secret:      NewSecretimport(owner, gate, ports.Broker),
		Settings:    NewSettings(owner, ports.Settings),
		Spaces:      NewSpaces(ports.Folders.Spaces),
		Storage:     NewStorage(owner, ports.Storage),
		Threads:     NewThreads(owner, gate, threadPorts(ports, states)),
	}
}

func constraintPorts(
	ports ImportPorts,
) (
	wired constrainthost.ConstraintsPorts,
) {
	wired = ports.Constraints
	wired.Folders = ports.Folders.Lister
	return wired
}

func decorationPorts(
	ports ImportPorts,
) (
	wired DecorationsPorts,
) {
	wired = ports.Decorations
	wired.Folders = ports.Folders.Lister
	return wired
}

func folderPorts(
	ports ImportPorts,
	states *callstate.CallStates,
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
	states *callstate.CallStates,
) (
	wired OperationsPorts,
) {
	wired = ports.Operations
	wired.Call = states
	return wired
}

func threadPorts(
	ports ImportPorts,
	states *callstate.CallStates,
) (
	wired threadport.ThreadsPorts,
) {
	wired = ports.Threads
	wired.Lister = ports.Folders.Lister
	wired.Reader = ports.Folders.Threads
	wired.Mover = ports.Folders.Mover
	wired.Call = states
	wired.Creations = states
	wired.Handoffs = NewHandoffNames(ports.Handoff)
	return wired
}
