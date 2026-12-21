package surface

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

type Calling interface {
	Tool(
		call scope.ContextCall,
		provider string,
	) (
		built model.Context,
		err error,
	)
	Exports(
		instance guest.Instance,
	) exporter.Exports
	Migrator(
		pool migratorport.ExportMigratePool,
		storage migratorport.ExportMigrateStorage,
		swap migratorport.ExportMigrateSwap,
	) migrator.Run
}
