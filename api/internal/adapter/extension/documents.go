package extension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type documentRow struct {
	Key  string `gorm:"primaryKey"`
	Body []byte
}

type DocumentTx[T any, K ~string] = interface {
	FindByKey(ctx context.Context, id K) (*T, error)
	Save(ctx context.Context, item T) error
	Delete(ctx context.Context, id K) error
	FindAll(ctx context.Context) ([]T, error)
	Native() any
}

type Documents[T any, K ~string] struct {
	db    *gorm.DB
	table string
	key   func(T) K
}

func NewDocuments[T any, K ~string](
	db *gorm.DB,
	table string,
	key func(T) K,
) (
	*Documents[T, K],
	error,
) {
	if err := db.Table(table).AutoMigrate(&documentRow{}); err != nil {
		return nil, fmt.Errorf("documents %s: migrate: %w", table, err)
	}
	return &Documents[T, K]{db: db, table: table, key: key}, nil
}

func (d *Documents[T, K]) Native() any {
	return d.db
}

func (d *Documents[T, K]) FindByKey(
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

func (d *Documents[T, K]) FindAll(
	ctx context.Context,
) (
	[]T,
	error,
) {
	var rows []documentRow
	if err := d.db.WithContext(ctx).Table(d.table).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("documents %s: list: %w", d.table, err)
	}
	items := make([]T, 0, len(rows))
	for _, row := range rows {
		item, err := decodeDocument[T](row)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, nil
}

func (d *Documents[T, K]) Save(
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

func (d *Documents[T, K]) Delete(
	ctx context.Context,
	id K,
) error {
	if err := d.db.WithContext(ctx).Table(d.table).Where("key = ?", string(id)).Delete(&documentRow{}).Error; err != nil {
		return fmt.Errorf("documents %s: delete %s: %w", d.table, id, err)
	}
	return nil
}

func (d *Documents[T, K]) Atomically(
	ctx context.Context,
	fn func(tx DocumentTx[T, K]) error,
) error {
	return d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&Documents[T, K]{db: tx, table: d.table, key: d.key})
	})
}

func decodeDocument[T any](
	row documentRow,
) (
	*T,
	error,
) {
	item := new(T)
	if err := json.Unmarshal(row.Body, item); err != nil {
		return nil, fmt.Errorf("documents: decode %s: %w", row.Key, err)
	}
	return item, nil
}
