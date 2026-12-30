package power

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var ErrClientRequired = problem.New(problem.InvalidArgument, "approving client is required")

type powerService struct {
	switcher Switcher
	clock    Clock
}

func (s *powerService) Enable(
	ctx context.Context,
	id string,
	client string,
	reviewed string,
) error {
	parsed, err := extension.NewID(id)
	if err != nil {
		return err
	}
	if client == "" {
		return ErrClientRequired
	}
	return s.switcher.Enable(ctx, parsed, registry.Decision{Client: client, At: s.clock.Now(), Reviewed: reviewed})
}

func (s *powerService) Disable(
	ctx context.Context,
	id string,
) error {
	parsed, err := extension.NewID(id)
	if err != nil {
		return err
	}
	return s.switcher.Disable(ctx, parsed)
}

func (s *powerService) Restart(
	id string,
) error {
	parsed, err := extension.NewID(id)
	if err != nil {
		return err
	}
	s.switcher.Restart(parsed)
	return nil
}

func New(
	switcher Switcher,
	clock Clock,
) Power {
	return &powerService{switcher: switcher, clock: clock}
}
