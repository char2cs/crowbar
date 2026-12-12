package internal

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const drainGrace = 4 * time.Second

type closer func(ctx context.Context) error

type step struct {
	name string
	open func(ctx context.Context, e env, in layers) (out layers, shut closer, err error)
}

func plain(
	open func(
		e env,
		in layers,
	) (
		out layers,
		shut closer,
		err error,
	),
) func(
	ctx context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	return func(
		_ context.Context,
		e env,
		in layers,
	) (
		layers,
		closer,
		error,
	) {
		return open(e, in)
	}
}

type opened struct {
	name  string
	close closer
}

type stack struct {
	layers layers
	opened []opened
}

func openStack(
	ctx context.Context,
	e env,
	steps []step,
) (
	s *stack,
	err error,
) {
	s = &stack{}
	for _, next := range steps {
		out, shut, openErr := next.open(ctx, e, s.layers)
		if openErr != nil {
			drain, cancel := context.WithTimeout(context.WithoutCancel(ctx), drainGrace)
			defer cancel()
			return nil, errors.Join(fmt.Errorf("internal: %s: %w", next.name, openErr), s.close(drain))
		}
		s.layers = out
		s.opened = append(s.opened, opened{name: next.name, close: shut})
	}
	return s, nil
}

func (s *stack) close(
	ctx context.Context,
) error {
	var errs []error
	for i := len(s.opened) - 1; i >= 0; i-- {
		if shut := s.opened[i].close; shut != nil {
			errs = append(errs, shut(ctx))
		}
	}
	s.opened = nil
	return errors.Join(errs...)
}
