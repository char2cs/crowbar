package extension

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type Entries struct {
	db *gorm.DB
}

func NewEntries(
	db *gorm.DB,
) (
	*Entries,
	error,
) {
	if err := db.AutoMigrate(&extensionEntry{}); err != nil {
		return nil, fmt.Errorf("extension entries: migrate: %w", err)
	}
	return &Entries{db: db}, nil
}

func (e *Entries) Get(
	ctx context.Context,
	owner domain.ExtensionID,
	key string,
) (
	entry extension.Entry,
	found bool,
	err error,
) {
	row, found, err := current(e.db.WithContext(ctx), string(owner), key)
	if err != nil {
		return extension.Entry{}, false, fmt.Errorf("extension entries: get %s: %w", key, err)
	}
	return extension.Entry{Value: row.Value, Revision: row.Revision}, found, nil
}

func (e *Entries) List(
	ctx context.Context,
	owner domain.ExtensionID,
	prefix string,
) (
	keys []string,
	err error,
) {
	err = e.db.WithContext(ctx).
		Model(&extensionEntry{}).
		Where("owner = ? AND substr(name, 1, ?) = ?", string(owner), utf8.RuneCountInString(prefix), prefix).
		Order("name").
		Pluck("name", &keys).Error
	if err != nil {
		return nil, fmt.Errorf("extension entries: list %q: %w", prefix, err)
	}
	return keys, nil
}

func (e *Entries) Set(
	ctx context.Context,
	owner domain.ExtensionID,
	key string,
	value []byte,
	ifRevision *uint64,
) (
	uint64,
	error,
) {
	op := extension.StorageOp{Kind: extension.StorageSet, Key: key, Value: value, IfRevision: ifRevision}
	revision, err := e.apply(ctx, string(owner), []extension.StorageOp{op})
	if err != nil {
		return 0, fmt.Errorf("extension entries: set %s: %w", key, err)
	}
	return revision, nil
}

func (e *Entries) Delete(
	ctx context.Context,
	owner domain.ExtensionID,
	key string,
	ifRevision *uint64,
) error {
	op := extension.StorageOp{Kind: extension.StorageDelete, Key: key, IfRevision: ifRevision}
	if _, err := e.apply(ctx, string(owner), []extension.StorageOp{op}); err != nil {
		return fmt.Errorf("extension entries: delete %s: %w", key, err)
	}
	return nil
}

func (e *Entries) Batch(
	ctx context.Context,
	owner domain.ExtensionID,
	ops []extension.StorageOp,
) error {
	if _, err := e.apply(ctx, string(owner), ops); err != nil {
		return fmt.Errorf("extension entries: batch: %w", err)
	}
	return nil
}

func (e *Entries) apply(
	ctx context.Context,
	owner string,
	ops []extension.StorageOp,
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
	ops []extension.StorageOp,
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
	op extension.StorageOp,
) (
	revision uint64,
	err error,
) {
	row, _, err := current(tx, owner, op.Key)
	if err != nil {
		return 0, err
	}
	if op.IfRevision != nil && *op.IfRevision != row.Revision {
		return 0, extension.Conflict{Revision: row.Revision}
	}
	if op.Kind == extension.StorageDelete {
		return 0, tx.Where("owner = ? AND name = ?", owner, op.Key).Delete(&extensionEntry{}).Error
	}
	row = extensionEntry{Owner: owner, Name: op.Key, Value: op.Value, Revision: row.Revision + 1}
	return row.Revision, tx.Save(&row).Error
}

func current(
	tx *gorm.DB,
	owner string,
	key string,
) (
	row extensionEntry,
	found bool,
	err error,
) {
	err = tx.Where("owner = ? AND name = ?", owner, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return extensionEntry{}, false, nil
	}
	return row, err == nil, err
}
