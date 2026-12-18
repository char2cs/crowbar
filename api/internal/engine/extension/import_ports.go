package extension

import (
	"crypto/rand"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/cover"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/operation"
)

func (e *Extension) importPorts(
	ports Ports,
) (
	wired contract.ImportPorts,
) {
	declared := declaration.Declared{Registry: ports.Registry}
	cover := contract.NewFolderCover(ports.Folders.Lister)
	return contract.ImportPorts{
		Folders:     folderImports(ports),
		Threads:     threadImports(ports),
		Operations:  operationImports(ports, e.operations),
		Storage:     ports.Storage,
		Constraints: contract.ConstraintsPorts{Store: e.constraints, Cover: cover},
		Decorations: contract.DecorationsPorts{Store: e.decorations, Cover: cover, Panels: declared},
		Broker:      ports.Broker,
		Random:      rand.Reader,
		Logger:      ports.Logger,
		Status:      contract.NewLogStatuses(),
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
) contract.FoldersPorts {
	return contract.FoldersPorts{
		Lister:      ports.Folders.Lister,
		Writer:      ports.Folders.Writer,
		Ignore:      ports.Folders.Ignore,
		Icons:       ports.Folders.Icons,
		Allocator:   ports.Folders.Allocator,
		Threads:     ports.Threads.Reader,
		Mover:       ports.Threads.Mover,
		Spaces:      ports.Spaces,
		Paths:       contract.NewOSPaths(),
		Allocations: ports.Folders.Allocations,
		Grants:      cover.Cover{Grants: ports.Registry.Grants(), Spaces: ports.Spaces},
	}
}

func threadImports(
	ports Ports,
) contract.ThreadsPorts {
	return contract.ThreadsPorts{
		Creator: ports.Threads.Creator,
		Poster:  ports.Threads.Poster,
		Deleter: ports.Threads.Deleter,
		Chain:   contract.NewThreadDepths(),
	}
}

func operationImports(
	ports Ports,
	ledger *operation.Ledger,
) contract.OperationsPorts {
	return contract.OperationsPorts{
		Starter:  ledger,
		Lease:    ports.Operations.Lease,
		Cancel:   ports.Operations.Cancel,
		Finisher: ledger,
	}
}
