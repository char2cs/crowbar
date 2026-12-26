package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type Contract interface {
	Action(
		call scope.ContextCall,
		origin event.Origin,
	) (
		built model.Context,
	)
	Event(
		call scope.ContextCall,
		name string,
	) (
		built model.Context,
		err error,
	)
	Slot(
		call scope.ContextCall,
	) (
		built model.Context,
		err error,
	)

	Tool(
		call scope.ContextCall,
		provider string,
	) (
		built model.Context,
		err error,
	)
	Exports(
		instance guest.Instance,
		owner extension.ID,
		name string,
	) exporter.Exports
	Migrator(
		pool migratorport.ExportMigratePool,
		storage migratorport.ExportMigrateStorage,
		swap migratorport.ExportMigrateSwap,
	) migrator.Run

	Imports(
		owner extension.ID,
		ports ImportPorts,
	) (
		host wit.Imports,
	)
}

func New(
	clock scope.ContextClock,
	ledger keyed.Ledger,
	leases operation.Lease,
	identifiers port.Identifiers,
) Contract {
	return &hub{clock: clock, ledger: ledger, leases: leases, identifiers: identifiers}
}
