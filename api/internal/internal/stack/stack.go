package stack

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const drainGrace = 4 * time.Second

type Stack struct {
	Layers Layers
	opened []opened
}

func Open(
	ctx context.Context,
	e Env,
	steps []Step,
) (
	s *Stack,
	err error,
) {
	s = &Stack{}
	for _, next := range steps {
		out, shut, openErr := next.Open(ctx, e, s.Layers)
		if openErr != nil {
			drain, cancel := context.WithTimeout(context.WithoutCancel(ctx), drainGrace)
			defer cancel()
			return nil, errors.Join(fmt.Errorf("internal: %s: %w", next.Name, openErr), s.Close(drain))
		}
		s.Layers = out
		s.opened = append(s.opened, opened{name: next.Name, close: shut})
	}
	return s, nil
}

func (s *Stack) Close(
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
