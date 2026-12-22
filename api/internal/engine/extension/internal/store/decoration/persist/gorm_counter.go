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
	var total int64
	query := c.db.WithContext(ctx).
		Model(&persisted.EntryRecord{}).
		Where("owner = ?", owner.String()).
		Where(classFilter(class), string(subject.TargetFile))
	if err = query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("decoration: count %s: %w", owner, err)
	}
	return int(total), nil
}

func classFilter(
	class subject.Class,
) (
	condition string,
) {
	if class == subject.ClassFile {
		return "target_kind = ?"
	}
	return "target_kind <> ?"
}
