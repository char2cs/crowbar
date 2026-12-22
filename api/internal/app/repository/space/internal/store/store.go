package store

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Store struct {
	rows adapterstore.Store[Record, string]
}

func New(
	db *gorm.DB,
) (
	*Store,
	error,
) {
	rows, err := gormstore.NewFromDB[Record, string](db)
	if err != nil {
		return nil, fmt.Errorf("space store: %w", err)
	}
	if err := db.Exec(outbox.Schema).Error; err != nil {
		return nil, fmt.Errorf("space store: outbox: %w", err)
	}
	return &Store{rows: rows}, nil
}

func (s *Store) List(
	ctx context.Context,
) (
	spaces []space.Space,
	err error,
) {
	records, err := s.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("space store: list: %w", err)
	}
	return spacesOf(records), nil
}

func (s *Store) Find(
	ctx context.Context,
	id string,
) (
	found space.Space,
	ok bool,
	err error,
) {
	record, err := s.rows.FindByKey(ctx, id)
	if err != nil {
		return space.Space{}, false, fmt.Errorf("space store: find %s: %w", id, err)
	}
	if record == nil {
		return space.Space{}, false, nil
	}
	return spaceOf(*record), true, nil
}

func (s *Store) Atomically(
	ctx context.Context,
	fn func(tx Tx) error,
) error {
	return s.rows.Atomically(ctx, func(tx adapterstore.Tx[Record, string]) error {
		return fn(Tx{tx: tx})
	})
}
