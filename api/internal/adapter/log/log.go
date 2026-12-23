package log

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/log/internal/table"
)

type Log interface {
	Append(
		ctx context.Context,
		facts ...journal.LogFact,
	) error
	Head(
		ctx context.Context,
		source string,
	) (
		int64,
		error,
	)
	ReadFrom(
		ctx context.Context,
		source string,
		after int64,
		limit int,
	) (
		[]journal.LogFact,
		error,
	)
	Advance(
		ctx context.Context,
		subscriber string,
		source string,
		seq int64,
	) error
	Cursor(
		ctx context.Context,
		subscriber string,
		source string,
	) (
		int64,
		error,
	)
	Put(
		ctx context.Context,
		letter event.Letter,
	) error
	List(
		ctx context.Context,
		subscriber string,
	) (
		[]event.Letter,
		error,
	)
	Delete(
		ctx context.Context,
		subscriber string,
		source string,
		seq int64,
	) error
	Retain(
		ctx context.Context,
		now time.Time,
	) error
}

func New(
	db *gorm.DB,
	reads *gorm.DB,
) (
	Log,
	error,
) {
	if err := db.AutoMigrate(
		&table.Fact{},
		&table.Floor{},
		&table.Cursor{},
		&table.DeadLetter{},
	); err != nil {
		return nil, fmt.Errorf("log: migrate: %w", err)
	}
	return struct {
		*cursor
		*deadLetter
		*fact
		*retention
	}{
		&cursor{db: db, reads: reads},
		&deadLetter{db: db, reads: reads},
		&fact{db: db, reads: reads},
		&retention{db: db},
	}, nil
}
