package gormstore

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
)

var errNoPrimaryKey = errors.New("no primary key field found")

type gormStore[T any, K comparable] struct {
	db    *gorm.DB
	pkCol string
}

func NewFromDB[T any, K comparable](
	db *gorm.DB,
) (
	store.ScopedStore[T, K],
	error,
) {
	var zero T
	if err := db.AutoMigrate(&zero); err != nil {
		return nil, fmt.Errorf("sqlite: migrate: %w", err)
	}
	pkCol, err := primaryKeyColumn[T](db)
	if err != nil {
		return nil, fmt.Errorf("sqlite: schema: %w", err)
	}
	return &gormStore[T, K]{db: db, pkCol: pkCol}, nil
}

func primaryKeyColumn[T any](
	db *gorm.DB,
) (
	string,
	error,
) {
	var zero T
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(&zero); err != nil {
		return "", fmt.Errorf("parse schema: %w", err)
	}
	namer := schema.NamingStrategy{}
	for _, field := range stmt.Schema.Fields {
		if field.PrimaryKey {
			return namer.ColumnName("", field.Name), nil
		}
	}
	return "", errNoPrimaryKey
}

func (s *gormStore[T, K]) Atomically(
	ctx context.Context,
	fn func(tx store.Tx[T, K]) error,
) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&gormTx[T, K]{gormStore: gormStore[T, K]{db: tx, pkCol: s.pkCol}})
	})
}

func (s *gormStore[T, K]) Save(
	ctx context.Context,
	item T,
) error {
	return s.db.WithContext(ctx).Save(&item).Error
}

func (s *gormStore[T, K]) Delete(
	ctx context.Context,
	id K,
) error {
	var zero T
	return s.db.WithContext(ctx).Where(s.pkCol+" = ?", id).Delete(&zero).Error
}

func (s *gormStore[T, K]) FindByKey(
	ctx context.Context,
	id K,
) (
	found *T,
	err error,
) {
	found = new(T)
	err = s.db.WithContext(ctx).Where(s.pkCol+" = ?", id).First(found).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return found, nil
}

func (s *gormStore[T, K]) FindAll(
	ctx context.Context,
) (
	items []T,
	err error,
) {
	if err = s.db.WithContext(ctx).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *gormStore[T, K]) FindAny(
	ctx context.Context,
	matches []T,
) (
	items []T,
	err error,
) {
	if len(matches) == 0 {
		return nil, nil
	}
	query := s.db.WithContext(ctx).Where(&matches[0])
	for i := range matches[1:] {
		query = query.Or(&matches[i+1])
	}
	if err = query.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *gormStore[T, K]) FindWhere(
	ctx context.Context,
	match T,
) (
	items []T,
	err error,
) {
	if err = s.db.WithContext(ctx).Where(&match).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
