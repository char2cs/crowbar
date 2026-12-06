package log

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm/clause"
)

type DeadLetter struct {
	EventID    string
	Subscriber string
	Attempts   int
	Reason     string
	Failed     time.Time
}

func (l *Log) Park(
	ctx context.Context,
	letter DeadLetter,
) error {
	row := logDeadLetter{
		EventID:    letter.EventID,
		Subscriber: letter.Subscriber,
		Attempts:   letter.Attempts,
		Reason:     letter.Reason,
		Failed:     letter.Failed.UnixNano(),
	}
	err := l.db.WithContext(ctx).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&row).Error
	if err != nil {
		return fmt.Errorf("log: park: %s/%s: %w", letter.Subscriber, letter.EventID, err)
	}
	return nil
}

func (l *Log) DeadLetters(
	ctx context.Context,
	subscriber string,
) (
	letters []DeadLetter,
	err error,
) {
	var rows []logDeadLetter
	err = l.db.WithContext(ctx).
		Where("subscriber = ?", subscriber).
		Order("failed ASC, event_id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("log: dead letters: %s: %w", subscriber, err)
	}
	for _, row := range rows {
		letters = append(letters, letterOf(row))
	}
	return letters, nil
}

func letterOf(
	row logDeadLetter,
) DeadLetter {
	return DeadLetter{
		EventID:    row.EventID,
		Subscriber: row.Subscriber,
		Attempts:   row.Attempts,
		Reason:     row.Reason,
		Failed:     time.Unix(0, row.Failed),
	}
}
