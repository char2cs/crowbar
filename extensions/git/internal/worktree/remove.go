package worktree

const forceFlag = "--force"

func (s *Service) Remove(
	repo string,
	path string,
) {
	s.remove(repo, path)
}

func (s *Service) ForceRemove(
	repo string,
	path string,
) {
	s.remove(repo, path, forceFlag)
}

func (s *Service) remove(
	repo string,
	path string,
	flags ...string,
) {
	if samePath(path, repo) || !s.owns(path) {
		s.logger.Warn("worktree: not a worktree Crowbar created; leaving it in place: " + path)
		return
	}
	args := append([]string{"worktree", "remove"}, flags...)
	_, err := s.require("worktree remove", repo, 0, append(args, path)...)
	s.warn("worktree remove failed (continuing)", err)
}
