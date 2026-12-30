package wiring

import (
	"crypto/rand"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gated"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

type Parts struct {
	Gate        gate.Gate
	Operations  supplier.Ledger
	Constraints constraint.Store
	Decorations decoration.Store
	Status      logstatus.Status
	Handoff     migrationhost.HandoffStore
	Opener      callhost.CallsOpener
	Settler     callhost.CallsSettler
	Leases      processport.ProcessLeases
	Providers   interopport.InteropProviders
	Errands     courier.Sender
	Denied      func(id extension.ID)
}

func Imports(
	ports wire.Ports,
	parts Parts,
	cover constraintport.ConstraintsCover,
) (
	wired contract.ImportPorts,
) {
	declared := declaration.New(ports.Registry.Declared)
	folders := folderImports(ports, cover)
	folders.Ignore = gated.NewIgnores(parts.Gate, folders.Ignore)
	return contract.ImportPorts{
		Folders:     folders,
		Threads:     threadImports(ports),
		Operations:  operationImports(ports, parts),
		Storage:     ports.Storage,
		Constraints: constraintport.ConstraintsPorts{Store: gated.NewConstraints(parts.Gate, parts.Constraints), Cover: cover, Declared: declared},
		Decorations: decorationhost.DecorationsPorts{Store: gated.NewDecorations(parts.Gate, parts.Decorations), Cover: cover, Declared: declared},
		Broker:      ports.Broker,
		Random:      rand.Reader,
		Logger:      ports.Logger,
		Status:      gated.NewStatuses(parts.Gate, parts.Status),
		Handoff:     parts.Handoff,
		Hosts:       ports.Registry.Contributing,
		Settings:    ports.Settings,
		Emitter:     ports.Emitter,
		EmitAtomic:  supplier.NewAtomic(ports.Stores.Revisions),
		Declared:    declared,
		Errands:     parts.Errands,
		Opener:      parts.Opener,
		Settler:     parts.Settler,
		Grants:      ports.Registry.Approvals.Grants(),
		Leases:      parts.Leases,
		Allocations: ports.Folders.Allocated,
		Templates:   ports.Registry.Contributing,
		Directory:   ports.Registry.Routing,
		Providers:   parts.Providers,
		Denied:      parts.Denied,
	}
}

func folderImports(
	ports wire.Ports,
	cover constraintport.ConstraintsCover,
) folderport.FoldersPorts {
	return folderport.FoldersPorts{
		Lister:      ports.Folders.Lister,
		Writer:      ports.Folders.Writer,
		Options:     ports.Folders.Options,
		Subtree:     ports.Folders.Subtree,
		Ignore:      ports.Folders.Ignore,
		Icons:       ports.Folders.Icons,
		Allocator:   ports.Folders.Allocator,
		Threads:     ports.Threads.Reader,
		Mover:       ports.Threads.Mover,
		Spaces:      ports.Spaces,
		Paths:       ownership.NewPaths(),
		Allocations: ports.Folders.Allocations,
		CrowbarHome: ports.CrowbarHome,
		Cover:       cover,
	}
}

func threadImports(
	ports wire.Ports,
) threadport.ThreadsPorts {
	return threadport.ThreadsPorts{
		Creator: ports.Threads.Creator,
		Poster:  ports.Threads.Poster,
		Deleter: ports.Threads.Deleter,
		Chain:   threadport.NewThreadDepths(),
	}
}

func operationImports(
	ports wire.Ports,
	parts Parts,
) operationport.OperationsPorts {
	return operationport.OperationsPorts{
		Starter:  gated.NewStarter(parts.Gate, parts.Operations),
		Lease:    ports.Operations.Lease,
		Cancel:   ports.Operations.Cancel,
		Finisher: parts.Operations,
	}
}
