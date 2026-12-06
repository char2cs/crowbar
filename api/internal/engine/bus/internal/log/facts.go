package log

import (
	"context"
	"errors"
)

var ErrBehindRetention = errors.New("log: cursor is behind retention")

type Facts interface {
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
	Head(
		ctx context.Context,
		source string,
	) (
		seq int64,
		err error,
	)
}
