package log

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/char2cs/crowbar/api/internal/adapter/log/internal/table"
)

type cursor struct {
	db    *gorm.DB
	reads *gorm.DB
}

func (l *cursor) Advance(
	ctx context.Context,
	subscriber string,
	source string,
	seq int64,
) error {
	row := table.Cursor{Subscriber: subscriber, Source: source, Seq: seq}
	err := l.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "subscriber"}, {Name: "source"}},
		DoUpdates: clause.Assignments(map[string]any{
			"seq": gorm.Expr("MAX(log_cursors.seq, ?)", seq),
		}),
	}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("log: advance: %s/%s: %w", subscriber, source, err)
	}
	return nil
}

func (l *cursor) Cursor(
	ctx context.Context,
	subscriber string,
	source string,
) (
	seq int64,
	err error,
) {
	var rows []table.Cursor
	err = l.reads.WithContext(ctx).
		Where("subscriber = ? AND source = ?", subscriber, source).
		Find(&rows).Error
	if err != nil {
		return 0, fmt.Errorf("log: cursor: %s/%s: %w", subscriber, source, err)
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].Seq, nil
}
