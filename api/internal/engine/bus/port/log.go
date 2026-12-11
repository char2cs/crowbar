package port

import (
	"context"
	"time"
)

type Log interface {
	Append(
		ctx context.Context,
		fact Fact,
	) error
	ReadFrom(
		ctx context.Context,
		source string,
		after int64,
		limit int,
	) (
		facts []Fact,
		err error,
	)
	Retain(
		ctx context.Context,
		now time.Time,
	) error
}
