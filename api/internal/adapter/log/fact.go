package log

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm/clause"
)

var ErrBehindRetention = errors.New("log: cursor is behind retention")

type Fact struct {
	Source  string
	Seq     int64
	ID      string
	Name    string
	Payload []byte
	Created time.Time
}

func (l *Log) Append(
	ctx context.Context,
	fact Fact,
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
	facts []Fact,
	err error,
) {
	floor, err := l.floor(ctx, source)
	if err != nil {
		return nil, err
	}
	if after < floor {
		return nil, ErrBehindRetention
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
) Fact {
	return Fact{
		Source:  row.Source,
		Seq:     row.Seq,
		ID:      row.ID,
		Name:    row.Name,
		Payload: row.Payload,
		Created: time.Unix(0, row.Created),
	}
}
