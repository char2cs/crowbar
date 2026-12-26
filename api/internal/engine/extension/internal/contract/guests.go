package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

func (h *hub) Exports(
	instance guest.Instance,
	owner extension.ID,
	name string,
) exporter.Exports {
	return exporter.New(instance, h.clock, h, h.leases, owner, name)
}

func (h *hub) Migrator(
	pool migratorport.ExportMigratePool,
	storage migratorport.ExportMigrateStorage,
	swap migratorport.ExportMigrateSwap,
) migrator.Run {
	return migrator.New(h, pool, storage, swap)
}
