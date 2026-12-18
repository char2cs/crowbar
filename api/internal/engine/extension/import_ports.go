package extension

import (
	"crypto/rand"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
)

func (e *Extension) importPorts(
	ports Ports,
) (
	wired contract.ImportPorts,
) {
	declared := declarations{registry: ports.Registry}
	cover := ownership.NewFolder(ports.Folders.Lister)
	return contract.ImportPorts{
		Folders:     folderImports(ports),
		Threads:     threadImports(ports),
		Operations:  operationImports(ports, e.operations),
		Storage:     ports.Storage,
		Constraints: constrainthost.Ports{Store: e.constraints, Cover: cover},
		Decorations: decorationhost.Ports{Store: e.decorations, Cover: cover, Panels: declared},
		Broker:      ports.Broker,
		Random:      rand.Reader,
		Logger:      ports.Logger,
		Status:      loghost.NewStatuses(),
		Handoff:     e.handoff,
		Hosts:       ports.Registry,
		Settings:    ports.Settings,
		Emitter:     ports.Emitter,
		EmitAtomic:  eventAtomic{base: ports.Stores.Revisions},
		Schemas:     declared,
		Opener:      e.continuations,
		Settler:     e.continuations,
		Grants:      ports.Registry.Grants(),
		Leases:      e.hosts,
		Allocations: ports.Folders.Allocated,
		Templates:   ports.Registry,
		Directory:   ports.Registry,
		Providers:   providerRouter{extension: e},
	}
}

func folderImports(
	ports Ports,
) folderport.Ports {
	return folderport.Ports{
		Lister:      ports.Folders.Lister,
		Writer:      ports.Folders.Writer,
		Ignore:      ports.Folders.Ignore,
		Icons:       ports.Folders.Icons,
		Allocator:   ports.Folders.Allocator,
		Threads:     ports.Threads.Reader,
		Mover:       ports.Threads.Mover,
		Spaces:      ports.Spaces,
		Paths:       ownership.NewOSPaths(),
		Allocations: ports.Folders.Allocations,
		Grants:      fsCover{grants: ports.Registry.Grants(), spaces: ports.Spaces},
	}
}

func threadImports(
	ports Ports,
) threadport.Ports {
	return threadport.Ports{
		Creator: ports.Threads.Creator,
		Poster:  ports.Threads.Poster,
		Deleter: ports.Threads.Deleter,
		Chain:   threadhost.NewThreadDepths(),
	}
}

func operationImports(
	ports Ports,
	ledger *operationLedger,
) operationhost.Ports {
	return operationhost.Ports{
		Starter:  ledger,
		Lease:    ports.Operations.Lease,
		Cancel:   ports.Operations.Cancel,
		Finisher: ledger,
	}
}
