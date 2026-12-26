package entry

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"

	"gorm.io/gorm"
)

type entries struct {
	db *gorm.DB
}

func New(
	db *gorm.DB,
) (
	Store,
	error,
) {
	if err := db.AutoMigrate(&entryRow{}); err != nil {
		return nil, fmt.Errorf("extension entries: migrate: %w", err)
	}
	return &entries{db: db}, nil
}

func (e *entries) Get(
	ctx context.Context,
	owner extension.ID,
	key string,
) (
	entry storage.Entry,
	found bool,
	err error,
) {
	row, found, err := current(e.db.WithContext(ctx), string(owner), key)
	if err != nil {
		return storage.Entry{}, false, fmt.Errorf("extension entries: get %s: %w", key, err)
	}
	return storage.Entry{Value: row.Value, Revision: row.Revision}, found, nil
}

func (e *entries) List(
	ctx context.Context,
	owner extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	err = e.db.WithContext(ctx).
		Model(&entryRow{}).
		Where("owner = ? AND NOT deleted AND substr(name, 1, ?) = ?", string(owner), utf8.RuneCountInString(prefix), prefix).
		Order("name").
		Pluck("name", &keys).Error
	if err != nil {
		return nil, fmt.Errorf("extension entries: list %q: %w", prefix, err)
	}
	return keys, nil
}

func (e *entries) Set(
	ctx context.Context,
	owner extension.ID,
	key string,
	value []byte,
	ifRevision *uint64,
) (
	uint64,
	error,
) {
	op := storage.Op{Kind: storage.Set, Key: key, Value: value, IfRevision: ifRevision}
	revision, err := e.apply(ctx, string(owner), []storage.Op{op})
	if err != nil {
		return 0, fmt.Errorf("extension entries: set %s: %w", key, err)
	}
	return revision, nil
}

func (e *entries) Delete(
	ctx context.Context,
	owner extension.ID,
	key string,
	ifRevision *uint64,
) error {
	op := storage.Op{Kind: storage.Delete, Key: key, IfRevision: ifRevision}
	if _, err := e.apply(ctx, string(owner), []storage.Op{op}); err != nil {
		return fmt.Errorf("extension entries: delete %s: %w", key, err)
	}
	return nil
}

func (e *entries) Batch(
	ctx context.Context,
	owner extension.ID,
	ops []storage.Op,
) error {
	if _, err := e.apply(ctx, string(owner), ops); err != nil {
		return fmt.Errorf("extension entries: batch: %w", err)
	}
	return nil
}

func (e *entries) Purge(
	ctx context.Context,
	owner extension.ID,
) error {
	err := e.db.WithContext(ctx).Where("owner = ?", string(owner)).Delete(&entryRow{}).Error
	if err != nil {
		return fmt.Errorf("extension entries: purge %s: %w", owner, err)
	}
	return nil
}

func (e *entries) apply(
	ctx context.Context,
	owner string,
	ops []storage.Op,
) (
	revision uint64,
	err error,
) {
	err = e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		revision, err = applyAll(tx, owner, ops)
		return err
	})
	return revision, err
}

func applyAll(
	tx *gorm.DB,
	owner string,
	ops []storage.Op,
) (
	revision uint64,
	err error,
) {
	for _, op := range ops {
		revision, err = applyOp(tx, owner, op)
		if err != nil {
			return 0, err
		}
	}
	return revision, nil
}

func applyOp(
	tx *gorm.DB,
	owner string,
	op storage.Op,
) (
	revision uint64,
	err error,
) {
	row, found, err := current(tx, owner, op.Key)
	if err != nil {
		return 0, err
	}
	if conflicts(op.IfRevision, row) {
		return 0, storage.Conflict{Revision: row.Revision}
	}
	if op.Kind == storage.Delete && !found {
		return 0, nil
	}
	row = entryRow{
		Owner:    owner,
		Name:     op.Key,
		Value:    op.Value,
		Revision: row.Revision + 1,
		Deleted:  op.Kind == storage.Delete,
	}
	if row.Deleted {
		return 0, tx.Save(&row).Error
	}
	return row.Revision, tx.Save(&row).Error
}

func current(
	tx *gorm.DB,
	owner string,
	key string,
) (
	row entryRow,
	found bool,
	err error,
) {
	err = tx.Where("owner = ? AND name = ?", owner, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entryRow{}, false, nil
	}
	return row, err == nil && !row.Deleted, err
}

func conflicts(
	ifRevision *uint64,
	row entryRow,
) bool {
	if ifRevision == nil || *ifRevision == row.Revision {
		return false
	}
	return !row.Deleted || *ifRevision != 0
}

func Apply(
	tx *gorm.DB,
	owner extension.ID,
	changed []changeset.Entry,
) error {
	for _, next := range changed {
		row := entryRow{
			Owner:    string(owner),
			Name:     next.Key,
			Value:    next.Value,
			Revision: next.Revision,
			Deleted:  next.Deleted,
		}
		if err := tx.Save(&row).Error; err != nil {
			return fmt.Errorf("extension entries: apply %s: %w", next.Key, err)
		}
	}
	return nil
}

func Sum(
	db *gorm.DB,
) func(context.Context, extension.ID) (uint64, error) {
	return func(
		ctx context.Context,
		owner extension.ID,
	) (
		bytes uint64,
		err error,
	) {
		err = db.WithContext(ctx).Model(&entryRow{}).
			Where("owner = ?", string(owner)).
			Select("COALESCE(SUM(LENGTH(value)), 0)").Scan(&bytes).Error
		return bytes, err
	}
}
