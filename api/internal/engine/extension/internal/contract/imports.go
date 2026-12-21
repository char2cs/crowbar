package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/binding"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/spacehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/systemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/valuehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func (h *hub) Imports(
	owner extension.ID,
	ports binding.ImportPorts,
) (
	host wit.Imports,
) {
	gate := processgate.NewProcessGate(owner, ports.Grants, ports.Leases)
	roots := processgate.NewProcessRoots(owner, ports.Allocations)
	states := callstate.NewCallStates()
	served := interop.NewInterop(h, ports.Directory, ports.Grants, ports.Providers)
	return wit.Imports{
		WallClock:   systemhost.NewWallClockImport(h.clock),
		Random:      systemhost.NewRandomImport(ports.Random),
		Calls:       callhost.NewCalls(owner, ports.Opener, ports.Settler),
		Constraints: constrainthost.NewConstraints(owner, constraintPorts(ports)),
		Decorations: decorationhost.NewDecorations(owner, decorationPorts(ports)),
		Events:      eventhost.NewEvents(owner, ports.Schemas, ports.Emitter, ports.EmitAtomic, h.clock),
		Folders:     folderhost.NewFolders(owner, folderPorts(ports, states)),
		Fs:          filesystemhost.NewFsimport(gate, roots, ports.Broker),
		Interop:     interop.NewImport(owner, served, states),
		Log:         loghost.NewLog(owner, ports.Logger, h.clock, ports.Status),
		Migration:   migrationhost.NewMigration(owner, ports.Handoff),
		Net:         networkhost.NewNetimport(owner, gate, ports.Hosts, ports.Broker),
		Operations:  operationhost.NewOperations(owner, operationPorts(ports, states)),
		Process:     processhost.NewProcessImport(owner, gate, roots, ports.Templates, ports.Broker),
		Secret:      valuehost.NewSecretimport(owner, gate, ports.Broker),
		Settings:    valuehost.NewSettings(owner, ports.Settings),
		Spaces:      spacehost.NewSpaces(ports.Folders.Spaces),
		Storage:     storagehost.NewStorage(owner, ports.Storage),
		Threads:     threadhost.NewThreads(owner, gate, threadPorts(ports, states)),
	}
}

func constraintPorts(
	ports binding.ImportPorts,
) (
	wired constrainthost.ConstraintsPorts,
) {
	wired = ports.Constraints
	wired.Folders = ports.Folders.Lister
	return wired
}

func decorationPorts(
	ports binding.ImportPorts,
) (
	wired decorationhost.DecorationsPorts,
) {
	wired = ports.Decorations
	wired.Folders = ports.Folders.Lister
	return wired
}

func folderPorts(
	ports binding.ImportPorts,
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
	ports binding.ImportPorts,
	states *callstate.CallStates,
) (
	wired operationhost.OperationsPorts,
) {
	wired = ports.Operations
	wired.Call = states
	return wired
}

func threadPorts(
	ports binding.ImportPorts,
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
	wired.Handoffs = migrationhost.NewHandoffNames(ports.Handoff)
	return wired
}
