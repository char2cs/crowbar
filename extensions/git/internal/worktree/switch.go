package worktree

func (s *Service) Detach(dir string) error {
	_, err := s.require("switch --detach", dir, 0, "switch", "--detach")
	return err
}

func (s *Service) Switch(
	dir string,
	branch string,
) error {
	_, err := s.require("switch", dir, 0, "switch", branch)
	return err
}
