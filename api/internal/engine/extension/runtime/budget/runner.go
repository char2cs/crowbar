package budget

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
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
	Suspend(name string) (resume func())
	Wrap(imports wit.Imports) (wrapped wit.Imports)
}

func Expired(
	err error,
) bool {
	return errors.Is(err, ErrWallClock) || errors.Is(err, context.DeadlineExceeded)
}
