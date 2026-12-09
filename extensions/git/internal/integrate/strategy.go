package integrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func (s *Service) SetMergeStrategy(
	key string,
	strategy lock.Strategy,
) error {
	if err := s.deps.Strategies.SetStrategy(key, strategy); err != nil {
		return fmt.Errorf("integrate: set merge strategy: %w", err)
	}
	return nil
}
