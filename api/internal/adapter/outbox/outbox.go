package outbox

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type Outbox struct {
	db *gorm.DB
}

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	*Outbox,
	error,
) {
	if err := db.WithContext(ctx).Exec(Schema).Error; err != nil {
		return nil, fmt.Errorf("outbox: migrate: %w", err)
	}
	return &Outbox{db: db}, nil
}

func (o *Outbox) ReadFrom(
	ctx context.Context,
	after int64,
	limit int,
) (
	entries []journal.Entry,
	err error,
) {
	err = o.db.WithContext(ctx).
		Table(Table).
		Select("seq", "fact").
		Where("seq > ?", after).
		Order("seq ASC").
		Limit(limit).
		Find(&entries).Error
	if err != nil {
		return nil, fmt.Errorf("outbox: read from %d: %w", after, err)
	}
	return entries, nil
}

func (o *Outbox) Trim(
	ctx context.Context,
	upTo int64,
) error {
	if err := o.db.WithContext(ctx).Exec("DELETE FROM outbox WHERE seq <= ?", upTo).Error; err != nil {
		return fmt.Errorf("outbox: trim to %d: %w", upTo, err)
	}
	return nil
}
