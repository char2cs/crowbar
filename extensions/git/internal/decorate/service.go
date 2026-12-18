package decorate

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

type Service struct {
	deps Deps
}

func New(deps Deps) *Service {
	return &Service{deps: deps}
}

func (s *Service) Refresh(
	checkout checkout.Checkout,
	threads []string,
) error {
	return errors.Join(
		s.pushSubtitle(checkout),
		s.pushBadges(checkout),
		s.Chips(checkout, threads),
	)
}

func (s *Service) set(
	target target.Target,
	surface string,
	items []view.Decoration,
) error {
	if len(items) == 0 {
		return s.clear(target, surface)
	}
	if err := s.deps.Decorations.Set(target, surface, items); err != nil {
		return fmt.Errorf("decorate: set %s %s: %w", surface, target.ID, err)
	}
	return nil
}

func (s *Service) clear(
	target target.Target,
	surface string,
) error {
	if err := s.deps.Decorations.Clear(target, surface); err != nil {
		return fmt.Errorf("decorate: clear %s %s: %w", surface, target.ID, err)
	}
	return nil
}
