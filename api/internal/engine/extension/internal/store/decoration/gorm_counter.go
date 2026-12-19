package decoration

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"gorm.io/gorm"
)

type gormCounter struct {
	db *gorm.DB
}

func (c gormCounter) Count(
	ctx context.Context,
	owner extension.ID,
	class Class,
) (
	count int,
	err error,
) {
	var total int64
	query := c.db.WithContext(ctx).
		Model(&EntryRecord{}).
		Where("owner = ?", owner.String()).
		Where(classFilter(class), string(TargetFile))
	if err = query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("decoration: count %s: %w", owner, err)
	}
	return int(total), nil
}

func classFilter(
	class Class,
) (
	condition string,
) {
	if class == ClassFile {
		return "target_kind = ?"
	}
	return "target_kind <> ?"
}
