package store

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
)

const purgeQuery = "DELETE FROM %s WHERE space = ?"

type Store struct {
	db *gorm.DB
}

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	Store,
	error,
) {
	err := db.WithContext(ctx).AutoMigrate(
		&FolderRecord{},
		&PlacementRecord{},
		&AllocationRecord{},
		&ignoreRow{},
		&iconRow{},
		&revisionRow{},
	)
	if err != nil {
		return Store{}, fmt.Errorf("folder store: migrate: %w", err)
	}
	if _, err := outbox.New(ctx, db); err != nil {
		return Store{}, fmt.Errorf("folder store: outbox: %w", err)
	}
	return Store{db: db}, nil
}

func (s Store) Purge(
	ctx context.Context,
	space string,
) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return purgeTables(tx, space)
	})
	if err != nil {
		return fmt.Errorf("folder store: purge %s: %w", space, err)
	}
	return nil
}

func purgeTables(
	tx *gorm.DB,
	space string,
) error {
	for _, table := range []string{
		foldersTable,
		placementsTable,
		allocationsTable,
		ignoreTable,
		iconsTable,
		revisionsTable,
	} {
		if err := tx.Exec(fmt.Sprintf(purgeQuery, table), space).Error; err != nil {
			return fmt.Errorf("%s: %w", table, err)
		}
	}
	return nil
}

func (s Store) IconRefs(
	ctx context.Context,
) (
	refs []string,
	err error,
) {
	err = s.db.WithContext(ctx).Table(iconsTable).Distinct("ref").Order("ref").Pluck("ref", &refs).Error
	if err != nil {
		return nil, fmt.Errorf("folder store: icon refs: %w", err)
	}
	return refs, nil
}
