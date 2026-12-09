package worktree

import "fmt"

func (s *Service) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added Added,
	err error,
) {
	onOrigin, err := s.HasTrackingBranch(repo, branch)
	if err == nil && onOrigin {
		return s.AddTracking(repo, path, branch)
	}
	if err = s.addRetrying("worktree add", repo, branch, "worktree", "add", path, branch); err != nil {
		return Added{}, fmt.Errorf("worktree: add %q: %w", branch, err)
	}
	tip, err := s.revParse(repo, localRefPrefix+branch)
	s.warn("could not resolve the branch tip; the fork point stays empty", err)
	return Added{StartSha: tip}, nil
}
