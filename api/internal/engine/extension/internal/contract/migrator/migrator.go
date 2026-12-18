package migrator

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	exportMigrate = "migrate"
	migrateKey    = "migrate/%d"
	swapFailure   = "contract: migrate: restore previous version: %w"
)

type Migrator interface {
	Migrate(
		ctx context.Context,
		request Request,
	) (
		restored bool,
		err error,
	)
}
type migrator struct {
	origins Origins
	pool    Pool
	storage Storage
	swap    Swap
}

func New(
	origins Origins,
	pool Pool,
	storage Storage,
	swap Swap,
) Migrator {
	return &migrator{origins: origins, pool: pool, storage: storage, swap: swap}
}

func (m *migrator) Migrate(
	ctx context.Context,
	request Request,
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

func (m *migrator) run(
	ctx context.Context,
	request Request,
) (
	err error,
) {
	built, err := m.context(request.From)
	if err != nil {
		return err
	}
	bounded, cancel := bound.Within(ctx, built)
	defer cancel()
	return export.SettledText(request.Instance.Call(bound.Bind(bounded, built), exportMigrate, request.From))
}

func (m *migrator) context(
	from uint32,
) (
	built model.Context,
	err error,
) {
	key := domain.IdempotencyKey(fmt.Sprintf(migrateKey, from))
	return m.origins.Migrate(key)
}
