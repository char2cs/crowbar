package internal

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const drainGrace = 4 * time.Second

type stack struct {
	builder *builder
	opened  []step
}

func openStack(
	ctx context.Context,
	b *builder,
	steps []step,
) (
	*stack,
	error,
) {
	s := &stack{builder: b}
	for _, next := range steps {
		if err := next.open(ctx); err != nil {
			err = fmt.Errorf("internal: %s: %w", next.name, err)
			drain, cancel := context.WithTimeout(context.WithoutCancel(ctx), drainGrace)
			defer cancel()
			return nil, errors.Join(err, s.close(drain))
		}
		s.opened = append(s.opened, next)
	}
	return s, nil
}

func (s *stack) close(
	ctx context.Context,
) error {
	var errs []error
	for i := len(s.opened) - 1; i >= 0; i-- {
		errs = append(errs, s.opened[i].close(ctx))
	}
	s.opened = nil
	return errors.Join(errs...)
}
