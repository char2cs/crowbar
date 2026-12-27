package budget

import (
	"context"
	"errors"
)

var ErrWallClock = errors.New("wall clock limit exceeded")

var ErrThreadCPU = errors.New("thread cpu clock unavailable")

type Runner interface {
	Run(
		ctx context.Context,
		limits Limits,
		call func(ctx context.Context) error,
	) (
		err error,
	)
}

func Expired(
	err error,
) bool {
	return errors.Is(err, ErrWallClock) || errors.Is(err, context.DeadlineExceeded)
}
