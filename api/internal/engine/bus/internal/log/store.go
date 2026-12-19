package log

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type Store interface {
	Append(
		ctx context.Context,
		fact journal.LogFact,
	) error
	ReadFrom(
		ctx context.Context,
		source string,
		after int64,
		limit int,
	) (
		facts []journal.LogFact,
		err error,
	)
	Retain(
		ctx context.Context,
		now time.Time,
	) error
}
