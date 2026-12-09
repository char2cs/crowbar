package worktree

func (s *Service) Prune(repo string) error {
	_, err := s.require("worktree prune", repo, 0, "worktree", "prune")
	return err
}
