package port

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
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
		seq int64,
		err error,
	)
	ReadFrom(
		ctx context.Context,
		source string,
		after int64,
		limit int,
	) (
		facts []journal.LogFact,
		err error,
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
		seq int64,
		err error,
	)
	Retain(
		ctx context.Context,
		now time.Time,
	) error
}
