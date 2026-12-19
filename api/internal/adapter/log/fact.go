package log

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm/clause"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func (l *Log) Append(
	ctx context.Context,
	fact journal.LogFact,
) error {
	if isSignal(fact.Name) {
		return ErrSignal
	}
	row := logFact{
		Source:  fact.Source,
		Seq:     fact.Seq,
		ID:      fact.ID,
		Name:    fact.Name,
		Payload: fact.Payload,
		Created: fact.Created.UnixNano(),
	}
	err := l.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&row).Error
	if err != nil {
		return fmt.Errorf("log: append: %s/%d: %w", fact.Source, fact.Seq, err)
	}
	return nil
}

func (l *Log) ReadFrom(
	ctx context.Context,
	source string,
	after int64,
	limit int,
) (
	facts []journal.LogFact,
	err error,
) {
	floor, err := l.floor(ctx, source)
	if err != nil {
		return nil, err
	}
	if after < floor {
		return nil, journal.ErrBehindRetention
	}
	var rows []logFact
	err = l.db.WithContext(ctx).
		Where("source = ? AND seq > ?", source, after).
		Order("seq ASC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("log: read: %s: %w", source, err)
	}
	for _, row := range rows {
		facts = append(facts, factOf(row))
	}
	return facts, nil
}

func factOf(
	row logFact,
) journal.LogFact {
	return journal.LogFact{
		Source:  row.Source,
		Seq:     row.Seq,
		ID:      row.ID,
		Name:    row.Name,
		Payload: row.Payload,
		Created: time.Unix(0, row.Created),
	}
}
