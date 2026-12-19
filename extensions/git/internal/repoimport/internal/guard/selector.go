package guard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

func (s *selector) Branches(top string) []string {
	if branches := s.forge.ProtectedBranches(top); len(branches) > 0 {
		return branches
	}
	return []string{setup.DefaultBranch(s.repos, top)}
}

func (s *selector) Exists(
	top string,
	branch string,
) (
	exists bool,
	err error,
) {
	local, err := s.branches.HasLocalBranch(top, branch)
	if err != nil || local {
		return local, err
	}
	return s.branches.HasTrackingBranch(top, branch)
}

type selector struct {
	forge    port.Forge
	repos    store.Repos
	branches port.Branches
}

func NewSelector(
	forge port.Forge,
	repos store.Repos,
	branches port.Branches,
) Selector {
	return &selector{forge: forge, repos: repos, branches: branches}
}
