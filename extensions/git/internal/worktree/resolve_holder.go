package worktree

import "slices"

func (s *Service) ResolveHolder(
	repo string,
	branch string,
) (
	holder Holder,
	err error,
) {
	s.warn("prune dead worktree registrations", s.Prune(repo))
	entries, err := s.List(repo)
	if err != nil {
		return Holder{}, err
	}
	index := slices.IndexFunc(entries, func(entry Entry) bool {
		return entry.Branch == branch
	})
	if index < 0 {
		return Holder{Kind: Free}, nil
	}
	return s.holderAt(repo, entries[index].Path), nil
}

func (s *Service) holderAt(
	repo string,
	path string,
) Holder {
	if samePath(path, repo) {
		return Holder{Kind: HeldByHome, Path: path}
	}
	if s.owns(path) {
		return Holder{Kind: HeldByManaged, Path: path}
	}
	return Holder{Kind: HeldByExternal, Path: path}
}
