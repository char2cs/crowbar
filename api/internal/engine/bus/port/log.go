package port

import (
	"context"
	"errors"
	"time"
)

var ErrBehindRetention = errors.New("log: cursor is behind retention")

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
