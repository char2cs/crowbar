package persist

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type gormCounter struct {
	db *gorm.DB
}

func (c gormCounter) Count(
	ctx context.Context,
	owner extension.ID,
	class subject.Class,
) (
	count int,
	err error,
) {
	var records []persisted.CountRecord
	err = c.db.WithContext(ctx).
		Where("owner = ? AND file = ?", owner.String(), class == subject.ClassFile).
		Limit(1).
		Find(&records).Error
	if err != nil {
		return 0, fmt.Errorf("decoration: count %s: %w", owner, err)
	}
	if len(records) == 0 {
		return 0, nil
	}
	return records[0].Value, nil
}
