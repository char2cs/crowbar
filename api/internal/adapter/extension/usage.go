package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"gorm.io/gorm"
)

type Usage struct {
	db *gorm.DB
}

func NewUsage(
	db *gorm.DB,
) *Usage {
	return &Usage{db: db}
}

func (u *Usage) Used(
	ctx context.Context,
	owner extension.ID,
) (
	bytes uint64,
	err error,
) {
	var entries, blobs uint64
	err = u.db.WithContext(ctx).Model(&extensionEntry{}).
		Where("owner = ?", string(owner)).
		Select("COALESCE(SUM(LENGTH(value)), 0)").Scan(&entries).Error
	if err != nil {
		return 0, fmt.Errorf("extension usage: entries of %s: %w", owner, err)
	}
	err = u.db.WithContext(ctx).Model(&extensionBlob{}).
		Where("owner = ?", string(owner)).
		Select("COALESCE(SUM(size), 0)").Scan(&blobs).Error
	if err != nil {
		return 0, fmt.Errorf("extension usage: blobs of %s: %w", owner, err)
	}
	return entries + blobs, nil
}
