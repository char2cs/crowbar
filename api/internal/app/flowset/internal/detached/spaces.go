package detached

import (
	"context"
)

type spaces struct {
	Remover
	finisher Finisher
}

func NewSpaces(
	flow Remover,
	finisher Finisher,
) Remover {
	return &spaces{Remover: flow, finisher: finisher}
}

func (s *spaces) Delete(
	ctx context.Context,
	space string,
) error {
	return s.finisher.Finish(ctx, func(ctx context.Context) error {
		return s.Remover.Delete(ctx, space)
	})
}
