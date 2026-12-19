package live

import (
	"context"
	"errors"
)

type Cleanups []func(ctx context.Context) error

func (c *Cleanups) Add(
	action func(ctx context.Context) error,
) {
	*c = append(*c, action)
}

func (c *Cleanups) Run(
	ctx context.Context,
) error {
	var failures []error
	for index := len(*c) - 1; index >= 0; index-- {
		failures = append(failures, (*c)[index](ctx))
	}
	*c = nil
	return errors.Join(failures...)
}
