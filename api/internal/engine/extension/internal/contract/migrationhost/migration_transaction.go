package migrationhost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/overlay"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
)

type migrationTransaction struct {
	ports    storageport.StoragePorts
	versions migratorport.ExportMigrateVersions
}

func NewTransaction(
	ports storageport.StoragePorts,
	versions migratorport.ExportMigrateVersions,
) migratorport.ExportMigrateStorage {
	return &migrationTransaction{ports: ports, versions: versions}
}

func (t *migrationTransaction) Transact(
	ctx context.Context,
	owner extension.ID,
	version int,
	run func(ctx context.Context) error,
) error {
	held := overlay.New(owner, t.ports)
	if err := run(overlay.With(ctx, held)); err != nil {
		return err
	}
	err := t.ports.Commits.Commit(ctx, owner, held.Changes(), func(write func(native any) error) error {
		return t.versions.Migrate(ctx, owner, version, write)
	})
	if err != nil {
		return fmt.Errorf("migration: commit %s: %w", owner, err)
	}
	return nil
}
