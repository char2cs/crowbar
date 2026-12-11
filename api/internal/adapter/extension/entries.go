package extension

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain"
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
	entry domain.StorageEntry,
	found bool,
	err error,
) {
	row, found, err := current(e.db.WithContext(ctx), string(owner), key)
	if err != nil {
		return domain.StorageEntry{}, false, fmt.Errorf("extension entries: get %s: %w", key, err)
	}
	return domain.StorageEntry{Value: row.Value, Revision: row.Revision}, found, nil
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
		Where("owner = ? AND NOT deleted AND substr(name, 1, ?) = ?", string(owner), utf8.RuneCountInString(prefix), prefix).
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
	op := domain.StorageOp{Kind: domain.StorageSet, Key: key, Value: value, IfRevision: ifRevision}
	revision, err := e.apply(ctx, string(owner), []domain.StorageOp{op})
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
	op := domain.StorageOp{Kind: domain.StorageDelete, Key: key, IfRevision: ifRevision}
	if _, err := e.apply(ctx, string(owner), []domain.StorageOp{op}); err != nil {
		return fmt.Errorf("extension entries: delete %s: %w", key, err)
	}
	return nil
}

func (e *Entries) Batch(
	ctx context.Context,
	owner domain.ExtensionID,
	ops []domain.StorageOp,
) error {
	if _, err := e.apply(ctx, string(owner), ops); err != nil {
		return fmt.Errorf("extension entries: batch: %w", err)
	}
	return nil
}

func (e *Entries) Purge(
	ctx context.Context,
	owner domain.ExtensionID,
) error {
	err := e.db.WithContext(ctx).Where("owner = ?", string(owner)).Delete(&extensionEntry{}).Error
	if err != nil {
		return fmt.Errorf("extension entries: purge %s: %w", owner, err)
	}
	return nil
}

func (e *Entries) apply(
	ctx context.Context,
	owner string,
	ops []domain.StorageOp,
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
	ops []domain.StorageOp,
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
	op domain.StorageOp,
) (
	revision uint64,
	err error,
) {
	row, found, err := current(tx, owner, op.Key)
	if err != nil {
		return 0, err
	}
	if conflicts(op.IfRevision, row) {
		return 0, domain.StorageConflict{Revision: row.Revision}
	}
	if op.Kind == domain.StorageDelete && !found {
		return 0, nil
	}
	row = extensionEntry{
		Owner:    owner,
		Name:     op.Key,
		Value:    op.Value,
		Revision: row.Revision + 1,
		Deleted:  op.Kind == domain.StorageDelete,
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
	row extensionEntry,
	found bool,
	err error,
) {
	err = tx.Where("owner = ? AND name = ?", owner, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return extensionEntry{}, false, nil
	}
	return row, err == nil && !row.Deleted, err
}

func conflicts(
	ifRevision *uint64,
	row extensionEntry,
) bool {
	if ifRevision == nil || *ifRevision == row.Revision {
		return false
	}
	return !row.Deleted || *ifRevision != 0
}
