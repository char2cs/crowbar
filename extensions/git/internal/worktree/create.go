package worktree

import "fmt"

func (s *Service) Create(
	repo string,
	path string,
	branch string,
	parent Parent,
) (
	added Added,
	err error,
) {
	onRemote, err := s.OnRemote(repo, branch)
	if err != nil {
		return Added{}, fmt.Errorf("worktree: create: %w", err)
	}
	if onRemote {
		return s.createTracking(repo, path, branch)
	}
	return s.createBranch(repo, path, branch, parent)
}

func (s *Service) createTracking(
	repo string,
	path string,
	branch string,
) (
	added Added,
	err error,
) {
	added, err = s.AddTracking(repo, path, branch)
	if err == nil || !s.freeHome(repo, branch) {
		return added, err
	}
	added, err = s.AddTracking(repo, path, branch)
	return s.markDetached(repo, branch, added, err)
}

func (s *Service) createBranch(
	repo string,
	path string,
	branch string,
	parent Parent,
) (
	added Added,
	err error,
) {
	added, err = s.AddBranch(repo, path, branch, s.ParentStart(repo, parent))
	if err == nil || !s.freeHome(repo, branch) {
		return added, err
	}
	added, err = s.AddBranch(repo, path, branch, s.ParentStart(repo, parent))
	return s.markDetached(repo, branch, added, err)
}

func (s *Service) freeHome(
	repo string,
	branch string,
) bool {
	holder, err := s.ResolveHolder(repo, branch)
	if err != nil || holder.Kind != HeldByHome {
		return false
	}
	return s.Detach(repo) == nil
}

func (s *Service) markDetached(
	repo string,
	branch string,
	added Added,
	err error,
) (
	result Added,
	resultErr error,
) {
	if err != nil {
		s.warn("re-attach main worktree after rollback", s.Switch(repo, branch))
		return Added{}, err
	}
	added.Detached = true
	return added, nil
}
