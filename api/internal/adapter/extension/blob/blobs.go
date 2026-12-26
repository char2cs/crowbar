package blob

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const maxBlobBytes = 8 << 20

var ErrTooLarge = problem.New(problem.InvalidArgument, "extension blob: larger than the store's payload limit")

type blobs struct {
	db    *gorm.DB
	store payloads
	gc    collector
}

func New(
	db *gorm.DB,
	store payloads,
	gc collector,
) (
	Store,
	error,
) {
	if err := db.AutoMigrate(&Row{}); err != nil {
		return nil, fmt.Errorf("extension blobs: migrate: %w", err)
	}
	return &blobs{db: db, store: store, gc: gc}, nil
}

func (b *blobs) GetBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
) (
	data []byte,
	found bool,
	err error,
) {
	var row Row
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

func (b *blobs) ListBlobs(
	ctx context.Context,
	owner extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	err = b.db.WithContext(ctx).
		Model(&Row{}).
		Where("owner = ? AND substr(name, 1, ?) = ?", string(owner), utf8.RuneCountInString(prefix), prefix).
		Order("name").
		Pluck("name", &keys).Error
	if err != nil {
		return nil, fmt.Errorf("extension blobs: list %q: %w", prefix, err)
	}
	return keys, nil
}

func (b *blobs) PutBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
	data []byte,
) error {
	if err := b.Check(key, data); err != nil {
		return err
	}
	prior, err := b.replace(ctx, Row{Owner: string(owner), Name: key, Size: int64(len(data))}, data)
	if err != nil {
		return fmt.Errorf("extension blobs: put %s: %w", key, err)
	}
	b.collect(ctx, prior)
	return nil
}

func (b *blobs) Check(
	key string,
	data []byte,
) error {
	if len(data) > maxBlobBytes {
		return fmt.Errorf("extension blobs: put %s: %w", key, ErrTooLarge)
	}
	return nil
}

func (b *blobs) Replace(
	ctx context.Context,
	owner extension.ID,
	changed []changeset.Blob,
	commit func(write func(tx *gorm.DB) error) error,
) error {
	var touched []string
	defer func() {
		b.collect(context.WithoutCancel(ctx), touched...)
	}()
	release := b.store.Naming()
	defer release()
	rows, err := b.staged(string(owner), changed, &touched)
	if err != nil {
		return fmt.Errorf("extension blobs: replace %s: %w", owner, err)
	}
	return commit(func(tx *gorm.DB) error {
		return writeRows(tx, string(owner), changed, rows, &touched)
	})
}

func (b *blobs) staged(
	owner string,
	changed []changeset.Blob,
	touched *[]string,
) (
	rows []Row,
	err error,
) {
	rows = make([]Row, len(changed))
	for i, next := range changed {
		if next.Deleted {
			continue
		}
		rows[i] = Row{Owner: owner, Name: next.Key, Size: int64(len(next.Data))}
		if rows[i].Ref, err = b.store.Put(next.Data); err != nil {
			return nil, fmt.Errorf("put %s: %w", next.Key, err)
		}
		*touched = append(*touched, rows[i].Ref)
	}
	return rows, nil
}

func writeRows(
	tx *gorm.DB,
	owner string,
	changed []changeset.Blob,
	rows []Row,
	touched *[]string,
) error {
	for i, next := range changed {
		prior, err := priorRef(tx, owner, next.Key)
		if err != nil {
			return fmt.Errorf("extension blobs: replace %s: %w", next.Key, err)
		}
		*touched = append(*touched, prior)
		if err = writeRow(tx, owner, next, rows[i]); err != nil {
			return fmt.Errorf("extension blobs: replace %s: %w", next.Key, err)
		}
	}
	return nil
}

func writeRow(
	tx *gorm.DB,
	owner string,
	next changeset.Blob,
	row Row,
) error {
	if next.Deleted {
		return tx.Where("owner = ? AND name = ?", owner, next.Key).Delete(&Row{}).Error
	}
	return tx.Save(&row).Error
}

func (b *blobs) DeleteBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
) error {
	prior, err := b.remove(ctx, string(owner), key)
	if err != nil {
		return fmt.Errorf("extension blobs: delete %s: %w", key, err)
	}
	b.collect(ctx, prior)
	return nil
}

func (b *blobs) replace(
	ctx context.Context,
	row Row,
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

func (b *blobs) remove(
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
		return tx.Where("owner = ? AND name = ?", owner, key).Delete(&Row{}).Error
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
	var row Row
	err := tx.Where("owner = ? AND name = ?", owner, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return row.Ref, err
}

func (b *blobs) Purge(
	ctx context.Context,
	owner extension.ID,
) error {
	refs, err := b.removeOwned(ctx, string(owner))
	if err != nil {
		return fmt.Errorf("extension blobs: purge %s: %w", owner, err)
	}
	b.collect(ctx, refs...)
	return nil
}

func (b *blobs) removeOwned(
	ctx context.Context,
	owner string,
) (
	refs []string,
	err error,
) {
	err = b.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&Row{}).Where("owner = ? AND ref != ''", owner).Distinct().Pluck("ref", &refs).Error
		if err != nil {
			return err
		}
		return tx.Where("owner = ?", owner).Delete(&Row{}).Error
	})
	return refs, err
}

func (b *blobs) collect(
	ctx context.Context,
	refs ...string,
) {
	named := slices.DeleteFunc(slices.Clone(refs), func(ref string) bool { return ref == "" })
	if len(named) == 0 {
		return
	}
	if err := b.gc.Collect(ctx, named...); err != nil {
		slog.WarnContext(ctx, "extension blobs: collect", "refs", named, "err", err)
	}
}

func HasTable(
	ctx context.Context,
	db *gorm.DB,
	name string,
) (
	bool,
	error,
) {
	var count int64
	err := db.WithContext(ctx).Raw("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name).Scan(&count).Error
	if err != nil {
		return false, fmt.Errorf("extension blobs: find table %s: %w", name, err)
	}
	return count > 0, nil
}

func Holds(
	db *gorm.DB,
) func(
	context.Context,
	[]string,
) (
	map[string]bool,
	error,
) {
	return func(
		ctx context.Context,
		refs []string,
	) (
		held map[string]bool,
		err error,
	) {
		statement := &gorm.Statement{DB: db}
		if err := statement.Parse(&Row{}); err != nil {
			return nil, fmt.Errorf("extension blobs: holds: %w", err)
		}
		migrated, err := HasTable(ctx, db, statement.Table)
		if err != nil || !migrated {
			return nil, err
		}
		var named []string
		if err := db.WithContext(ctx).Model(&Row{}).Where("ref IN ?", refs).Pluck("ref", &named).Error; err != nil {
			return nil, fmt.Errorf("extension blobs: holds: %w", err)
		}
		held = make(map[string]bool, len(named))
		for _, ref := range named {
			held[ref] = true
		}
		return held, nil
	}
}
