package document

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"

	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
)

type documents[T any, K ~string] struct {
	db    *gorm.DB
	table string
	key   func(T) K
}

func New[T any, K ~string](
	db *gorm.DB,
	table string,
	key func(T) K,
) (
	Store[T, K],
	error,
) {
	if err := db.Table(table).AutoMigrate(&documentRow{}); err != nil {
		return nil, fmt.Errorf("documents %s: migrate: %w", table, err)
	}
	return &documents[T, K]{db: db, table: table, key: key}, nil
}

func (d *documents[T, K]) Native() any {
	return d.db
}

func (d *documents[T, K]) FindByKey(
	ctx context.Context,
	id K,
) (
	*T,
	error,
) {
	var row documentRow
	err := d.db.WithContext(ctx).Table(d.table).Where("key = ?", string(id)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("documents %s: find %s: %w", d.table, id, err)
	}
	return decodeDocument[T](row)
}

func (d *documents[T, K]) FindAll(
	ctx context.Context,
) (
	items []T,
	err error,
) {
	var rows []documentRow
	if err := d.db.WithContext(ctx).Table(d.table).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("documents %s: list: %w", d.table, err)
	}
	items = make([]T, 0, len(rows))
	for _, row := range rows {
		item, decodeErr := decodeDocument[T](row)
		if decodeErr != nil {
			return nil, decodeErr
		}
		items = append(items, *item)
	}
	return items, nil
}

func (d *documents[T, K]) Save(
	ctx context.Context,
	item T,
) error {
	body, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("documents %s: encode: %w", d.table, err)
	}
	key := string(d.key(item))
	if err := d.db.WithContext(ctx).Table(d.table).Save(&documentRow{Key: key, Body: body}).Error; err != nil {
		return fmt.Errorf("documents %s: save %s: %w", d.table, key, err)
	}
	return nil
}

func (d *documents[T, K]) Delete(
	ctx context.Context,
	id K,
) error {
	if err := d.db.WithContext(ctx).Table(d.table).Where("key = ?", string(id)).Delete(&documentRow{}).Error; err != nil {
		return fmt.Errorf("documents %s: delete %s: %w", d.table, id, err)
	}
	return nil
}

func (d *documents[T, K]) Atomically(
	ctx context.Context,
	fn func(tx adapterstore.Tx[T, K]) error,
) error {
	return d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&documents[T, K]{db: tx, table: d.table, key: d.key})
	})
}

func (d *documents[T, K]) AtomicallyWithin(
	ctx context.Context,
	native any,
	fn func(tx adapterstore.Tx[T, K]) error,
) error {
	outer, ok := native.(*gorm.DB)
	if !ok {
		return fmt.Errorf("documents %s: transaction is %T, not *gorm.DB", d.table, native)
	}
	joined := &documents[T, K]{db: outer, table: d.table, key: d.key}
	return joined.Atomically(ctx, fn)
}

func decodeDocument[T any](
	row documentRow,
) (
	item *T,
	err error,
) {
	item = new(T)
	if err = json.Unmarshal(row.Body, item); err != nil {
		return nil, fmt.Errorf("documents: decode %s: %w", row.Key, err)
	}
	return item, nil
}
