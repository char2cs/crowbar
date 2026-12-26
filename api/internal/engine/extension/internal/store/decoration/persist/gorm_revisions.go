package persist

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

const bumpRevision = `INSERT INTO extension_decoration_revisions (space, value) VALUES (?, 1)
ON CONFLICT (space) DO UPDATE SET value = value + 1
RETURNING value`

type gormRevisions struct {
	db *gorm.DB
}

func (r gormRevisions) Current(
	ctx context.Context,
	space string,
) (
	value uint64,
	err error,
) {
	var records []persisted.RevisionRecord
	err = r.db.WithContext(ctx).Where("space = ?", space).Limit(1).Find(&records).Error
	if err != nil {
		return 0, fmt.Errorf("decoration: current revision %s: %w", space, err)
	}
	if len(records) == 0 {
		return 0, nil
	}
	return records[0].Value, nil
}

func (r gormRevisions) Bump(
	ctx context.Context,
	space string,
) (
	value uint64,
	err error,
) {
	err = r.db.WithContext(ctx).Raw(bumpRevision, space).Row().Scan(&value)
	if err != nil {
		return 0, fmt.Errorf("decoration: bump revision %s: %w", space, err)
	}
	return value, nil
}
