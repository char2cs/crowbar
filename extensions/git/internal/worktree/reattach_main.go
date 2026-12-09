package worktree

func (s *Service) ReattachMain(
	repo string,
	branch string,
) {
	entries, err := s.List(repo)
	mainDetached := len(entries) > 0 && entries[0].Branch == ""
	if err != nil || !mainDetached {
		return
	}
	tip, err := s.revParse(repo, localRefPrefix+branch)
	if err != nil || tip != entries[0].Head {
		return
	}
	s.warn("re-attach main checkout to the default branch (continuing)", s.Switch(repo, branch))
}
