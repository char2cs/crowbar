package contract

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	exportMigrate = "migrate"
	migrateKey    = "migrate/%d"
	swapFailure   = "contract: migrate: restore previous version: %w"
)

type ExportMigrator struct {
	contract *Contract
	pool     migratorport.ExportMigratePool
	storage  migratorport.ExportMigrateStorage
	swap     migratorport.ExportMigrateSwap
}

func (c *Contract) Migrator(
	pool migratorport.ExportMigratePool,
	storage migratorport.ExportMigrateStorage,
	swap migratorport.ExportMigrateSwap,
) *ExportMigrator {
	return &ExportMigrator{contract: c, pool: pool, storage: storage, swap: swap}
}

func (m *ExportMigrator) Migrate(
	ctx context.Context,
	request ExportMigrateRequest,
) (
	restored bool,
	err error,
) {
	err = m.pool.Exclusive(ctx, request.Extension, func(exclusive context.Context) error {
		return m.storage.Transact(exclusive, request.Extension, func(inside context.Context) error {
			return m.run(inside, request)
		})
	})
	if err == nil {
		return false, nil
	}
	restored, swapErr := m.swap.Restore(ctx, request.Extension)
	if swapErr != nil {
		return false, errors.Join(err, fmt.Errorf(swapFailure, swapErr))
	}
	return restored, err
}

func (m *ExportMigrator) run(
	ctx context.Context,
	request ExportMigrateRequest,
) (
	err error,
) {
	built, err := m.context(request.From)
	if err != nil {
		return err
	}
	bounded, cancel := bound.Within(ctx, built)
	defer cancel()
	return exporter.SettledText(request.Instance.Call(bound.Bind(bounded, built), exportMigrate, request.From))
}

func (m *ExportMigrator) context(
	from uint32,
) (
	built model.Context,
	err error,
) {
	key := idempotency.Key(fmt.Sprintf(migrateKey, from))
	return m.contract.named(scope.ContextCall{IdempotencyKey: key}, origin.KindEvent, scope.MigrateOrigin, ceiling.MigrateWallClock)
}
