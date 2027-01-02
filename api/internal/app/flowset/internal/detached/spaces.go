package detached

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

type Remover interface {
	Delete(
		ctx context.Context,
		space string,
	) error
	Run(
		ctx context.Context,
		task owned.Task,
	) error
}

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
