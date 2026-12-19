package log

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Store interface {
	Append(
		ctx context.Context,
		fact event.LogFact,
	) error
	ReadFrom(
		ctx context.Context,
		source string,
		after int64,
		limit int,
	) (
		facts []event.LogFact,
		err error,
	)
	Retain(
		ctx context.Context,
		now time.Time,
	) error
}
