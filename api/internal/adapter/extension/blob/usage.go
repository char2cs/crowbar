package blob

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type usage struct {
	db      *gorm.DB
	entries func(context.Context, extension.ID) (uint64, error)
}

func NewUsage(
	db *gorm.DB,
	entries func(context.Context, extension.ID) (uint64, error),
) interface {
	Used(
		ctx context.Context,
		owner extension.ID,
	) (
		uint64,
		error,
	)
} {
	return &usage{db: db, entries: entries}
}

func (u *usage) Used(
	ctx context.Context,
	owner extension.ID,
) (
	bytes uint64,
	err error,
) {
	entries, err := u.entries(ctx, owner)
	if err != nil {
		return 0, fmt.Errorf("extension usage: entries of %s: %w", owner, err)
	}
	var blobs uint64
	err = u.db.WithContext(ctx).Model(&Row{}).
		Where("owner = ?", string(owner)).
		Select("COALESCE(SUM(size), 0)").Scan(&blobs).Error
	if err != nil {
		return 0, fmt.Errorf("extension usage: blobs of %s: %w", owner, err)
	}
	return entries + blobs, nil
}
