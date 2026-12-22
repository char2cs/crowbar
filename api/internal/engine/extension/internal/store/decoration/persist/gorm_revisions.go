package persist

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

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
) error {
	next := clause.OnConflict{
		Columns:   []clause.Column{{Name: "space"}},
		DoUpdates: clause.Assignments(map[string]any{"value": gorm.Expr("value + 1")}),
	}
	err := r.db.WithContext(ctx).Clauses(next).Create(&persisted.RevisionRecord{Space: space, Value: 1}).Error
	if err != nil {
		return fmt.Errorf("decoration: bump revision %s: %w", space, err)
	}
	return nil
}
