package variant

import (
	"context"
	"errors"
)

type cleanups []func(ctx context.Context) error

func (c *cleanups) Add(
	action func(ctx context.Context) error,
) {
	*c = append(*c, action)
}

func (c *cleanups) Run(
	ctx context.Context,
) error {
	var failures []error
	for index := len(*c) - 1; index >= 0; index-- {
		failures = append(failures, (*c)[index](ctx))
	}
	*c = nil
	return errors.Join(failures...)
}
