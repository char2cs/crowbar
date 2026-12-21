package power

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type powerService struct {
	switcher Switcher
}

func (s *powerService) Enable(
	ctx context.Context,
	id string,
) error {
	parsed, err := extension.NewID(id)
	if err != nil {
		return err
	}
	return s.switcher.Enable(ctx, parsed)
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
) Power {
	return &powerService{switcher: switcher}
}
