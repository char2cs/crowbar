package worktree

const headRev = "HEAD"

func (s *Service) ParentStart(
	repo string,
	parent Parent,
) string {
	if parent.Branch == "" {
		return s.detachedHead(parent.Worktree)
	}
	if !s.HasRemoteBranch(repo, parent.Branch) {
		return parent.Branch
	}
	if err := s.fetchBranch(repo, parent.Branch); err != nil {
		s.warn("could not fetch parent from origin; branching from local tip", err)
		return parent.Branch
	}
	tip, err := s.revParse(repo, originPrefix+parent.Branch)
	if err != nil {
		s.warn("origin parent ref unresolved after fetch; branching from local tip", err)
		return parent.Branch
	}
	return tip
}

func (s *Service) detachedHead(worktree string) string {
	if worktree == "" {
		return ""
	}
	head, err := s.revParse(worktree, headRev)
	s.warn("detached parent HEAD unresolved", err)
	return head
}
