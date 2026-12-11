package extension

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const maxBlobBytes = 8 << 20

var ErrTooLarge = problem.New(problem.InvalidArgument, "extension blob: larger than the store's payload limit")

type Blobs struct {
	db    *gorm.DB
	store payloads
	gc    collector
}

func NewBlobs(
	db *gorm.DB,
	store payloads,
	gc collector,
) (
	*Blobs,
	error,
) {
	if err := db.AutoMigrate(&extensionBlob{}); err != nil {
		return nil, fmt.Errorf("extension blobs: migrate: %w", err)
	}
	return &Blobs{db: db, store: store, gc: gc}, nil
}

func (b *Blobs) GetBlob(
	ctx context.Context,
	owner domain.ExtensionID,
	key string,
) (
	data []byte,
	found bool,
	err error,
) {
	var row extensionBlob
	err = b.db.WithContext(ctx).Where("owner = ? AND name = ?", string(owner), key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("extension blobs: get %s: %w", key, err)
	}
	if row.Ref == "" {
		return []byte{}, true, nil
	}
	data, err = b.store.Get(row.Ref)
	if err != nil {
		return nil, false, fmt.Errorf("extension blobs: get %s: %w", key, err)
	}
	return data, true, nil
}

func (b *Blobs) ListBlobs(
	ctx context.Context,
	owner domain.ExtensionID,
	prefix string,
) (
	keys []string,
	err error,
) {
	err = b.db.WithContext(ctx).
		Model(&extensionBlob{}).
		Where("owner = ? AND substr(name, 1, ?) = ?", string(owner), utf8.RuneCountInString(prefix), prefix).
		Order("name").
		Pluck("name", &keys).Error
	if err != nil {
		return nil, fmt.Errorf("extension blobs: list %q: %w", prefix, err)
	}
	return keys, nil
}

func (b *Blobs) PutBlob(
	ctx context.Context,
	owner domain.ExtensionID,
	key string,
	data []byte,
) error {
	if len(data) > maxBlobBytes {
		return fmt.Errorf("extension blobs: put %s: %w", key, ErrTooLarge)
	}
	prior, err := b.replace(ctx, extensionBlob{Owner: string(owner), Name: key, Size: int64(len(data))}, data)
	if err != nil {
		return fmt.Errorf("extension blobs: put %s: %w", key, err)
	}
	b.collect(ctx, prior)
	return nil
}

func (b *Blobs) DeleteBlob(
	ctx context.Context,
	owner domain.ExtensionID,
	key string,
) error {
	prior, err := b.remove(ctx, string(owner), key)
	if err != nil {
		return fmt.Errorf("extension blobs: delete %s: %w", key, err)
	}
	b.collect(ctx, prior)
	return nil
}

func (b *Blobs) replace(
	ctx context.Context,
	row extensionBlob,
	data []byte,
) (
	prior string,
	err error,
) {
	release := b.store.Naming()
	defer release()
	row.Ref, err = b.store.Put(data)
	if err != nil {
		return "", err
	}
	err = b.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		prior, err = priorRef(tx, row.Owner, row.Name)
		if err != nil {
			return err
		}
		return tx.Save(&row).Error
	})
	return prior, err
}

func (b *Blobs) remove(
	ctx context.Context,
	owner string,
	key string,
) (
	prior string,
	err error,
) {
	err = b.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		prior, err = priorRef(tx, owner, key)
		if err != nil {
			return err
		}
		return tx.Where("owner = ? AND name = ?", owner, key).Delete(&extensionBlob{}).Error
	})
	return prior, err
}

func priorRef(
	tx *gorm.DB,
	owner string,
	key string,
) (
	string,
	error,
) {
	var row extensionBlob
	err := tx.Where("owner = ? AND name = ?", owner, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return row.Ref, err
}

func (b *Blobs) Purge(
	ctx context.Context,
	owner domain.ExtensionID,
) error {
	refs, err := b.removeOwned(ctx, string(owner))
	if err != nil {
		return fmt.Errorf("extension blobs: purge %s: %w", owner, err)
	}
	for _, ref := range refs {
		b.collect(ctx, ref)
	}
	return nil
}

func (b *Blobs) removeOwned(
	ctx context.Context,
	owner string,
) (
	refs []string,
	err error,
) {
	err = b.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&extensionBlob{}).Where("owner = ? AND ref != ''", owner).Distinct().Pluck("ref", &refs).Error
		if err != nil {
			return err
		}
		return tx.Where("owner = ?", owner).Delete(&extensionBlob{}).Error
	})
	return refs, err
}

func (b *Blobs) collect(
	ctx context.Context,
	ref string,
) {
	if ref == "" {
		return
	}
	err := b.gc.Collect(ref, b.referenced(ctx))
	if err != nil {
		slog.WarnContext(ctx, "extension blobs: collect", "ref", ref, "err", err)
	}
}

func (b *Blobs) referenced(
	ctx context.Context,
) func(string) (bool, error) {
	return func(
		candidate string,
	) (
		bool,
		error,
	) {
		var count int64
		err := b.db.WithContext(ctx).Model(&extensionBlob{}).Where("ref = ?", candidate).Count(&count).Error
		return count > 0, err
	}
}
