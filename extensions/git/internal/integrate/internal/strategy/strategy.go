package strategy

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

const Kind = "git.set-merge-strategy"

func (s *planner) SetMergeStrategy(
	key string,
	strategy scope.Strategy,
) error {
	if err := s.session.Deps().Strategies.SetStrategy(key, strategy); err != nil {
		return fmt.Errorf("integrate: set merge strategy: %w", err)
	}
	return nil
}

func New(session *lifecycle.Session) Strategist {
	return &planner{session: session}
}
