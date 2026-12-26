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

const appendBatch = 500

type fact struct {
	db    *gorm.DB
	reads *gorm.DB
}

func (l *fact) Append(
	ctx context.Context,
	facts ...journal.LogFact,
) error {
	rows := make([]table.Fact, 0, len(facts))
	for _, fact := range facts {
		if isSignal(fact.Name) {
			return ErrSignal
		}
		rows = append(rows, rowOf(fact))
	}
	if len(rows) == 0 {
		return nil
	}
	err := l.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(&rows, appendBatch).Error
	if err != nil {
		return fmt.Errorf("log: append: %s/%d: %w", rows[0].Source, rows[0].Seq, err)
	}
	return nil
}

func rowOf(
	fact journal.LogFact,
) table.Fact {
	return table.Fact{
		Source:  fact.Source,
		Seq:     fact.Seq,
		ID:      fact.ID,
		Name:    fact.Name,
		Payload: fact.Payload,
		Created: fact.Created.UnixNano(),
	}
}

func (l *fact) Head(
	ctx context.Context,
	source string,
) (
	seq int64,
	err error,
) {
	floor, err := floorOf(ctx, l.reads, source)
	if err != nil {
		return 0, err
	}
	err = l.reads.WithContext(ctx).
		Model(&table.Fact{}).
		Where("source = ?", source).
		Select("COALESCE(MAX(seq), 0)").
		Scan(&seq).Error
	if err != nil {
		return 0, fmt.Errorf("log: head: %s: %w", source, err)
	}
	return max(floor, seq), nil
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
	floor, err := floorOf(ctx, l.reads, source)
	if err != nil {
		return nil, err
	}
	if after < floor {
		return nil, journal.ErrBehindRetention
	}
	var rows []table.Fact
	err = l.reads.WithContext(ctx).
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
