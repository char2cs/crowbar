package log

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"gorm.io/gorm/clause"

	"github.com/char2cs/crowbar/api/internal/adapter/log/internal/table"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type fact struct {
	db *gorm.DB
}

func (l *fact) Append(
	ctx context.Context,
	fact journal.LogFact,
) error {
	if isSignal(fact.Name) {
		return ErrSignal
	}
	row := table.Fact{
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

func (l *fact) ReadFrom(
	ctx context.Context,
	source string,
	after int64,
	limit int,
) (
	facts []journal.LogFact,
	err error,
) {
	floor, err := floorOf(ctx, l.db, source)
	if err != nil {
		return nil, err
	}
	if after < floor {
		return nil, journal.ErrBehindRetention
	}
	var rows []table.Fact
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
	row table.Fact,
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
