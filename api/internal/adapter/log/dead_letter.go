package log

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm/clause"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (l *Log) Put(
	ctx context.Context,
	letter event.Letter,
) error {
	row := logDeadLetter{
		Subscriber: letter.Subscriber,
		Source:     letter.Source,
		Seq:        letter.Seq,
		Target:     letter.Target,
		Name:       letter.Name,
		Payload:    letter.Payload,
		Reason:     letter.Reason,
		Attempts:   letter.Attempts,
		Created:    letter.Created.UnixNano(),
	}
	err := l.db.WithContext(ctx).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&row).Error
	if err != nil {
		return fmt.Errorf("log: put dead letter: %s/%s/%d: %w", letter.Subscriber, letter.Source, letter.Seq, err)
	}
	return nil
}

func (l *Log) List(
	ctx context.Context,
	subscriber string,
) (
	letters []event.Letter,
	err error,
) {
	var rows []logDeadLetter
	err = l.db.WithContext(ctx).
		Where("subscriber = ?", subscriber).
		Order("created ASC, source ASC, seq ASC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("log: list dead letters: %s: %w", subscriber, err)
	}
	for _, row := range rows {
		letters = append(letters, letterOf(row))
	}
	return letters, nil
}

func (l *Log) Delete(
	ctx context.Context,
	subscriber string,
	source string,
	seq int64,
) error {
	err := l.db.WithContext(ctx).
		Where("subscriber = ? AND source = ? AND seq = ?", subscriber, source, seq).
		Delete(&logDeadLetter{}).Error
	if err != nil {
		return fmt.Errorf("log: delete dead letter: %s/%s/%d: %w", subscriber, source, seq, err)
	}
	return nil
}

func (l *Log) Count(
	ctx context.Context,
) (
	count int,
	err error,
) {
	var total int64
	if err := l.db.WithContext(ctx).Model(&logDeadLetter{}).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("log: count dead letters: %w", err)
	}
	return int(total), nil
}

func letterOf(
	row logDeadLetter,
) event.Letter {
	return event.Letter{
		Subscriber: row.Subscriber,
		Target:     row.Target,
		Source:     row.Source,
		Seq:        row.Seq,
		Name:       row.Name,
		Payload:    row.Payload,
		Reason:     row.Reason,
		Attempts:   row.Attempts,
		Created:    time.Unix(0, row.Created),
	}
}
