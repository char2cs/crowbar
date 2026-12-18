package discard

import "slices"

func (s *Service) folderOf(req RepoRequest) (
	all []Folder,
	held Folder,
	err error,
) {
	all, err = s.listAll(req.Space)
	if err != nil {
		return nil, Folder{}, err
	}
	held, err = find(all, req.Key)
	if err != nil {
		return nil, Folder{}, err
	}
	return all, held, nil
}

func (s *Service) repoOf(req RepoRequest) (
	all []Folder,
	repo Folder,
	err error,
) {
	all, repo, err = s.folderOf(req)
	if err != nil {
		return nil, Folder{}, err
	}
	if repo.Kind != KindRepo {
		return nil, Folder{}, RefusedError{Key: req.Key, Reason: "not a repository"}
	}
	return all, repo, nil
}

func (s *Service) repoTeardowns(
	all []Folder,
	repo Folder,
) (
	p plan,
	tds []teardown,
	err error,
) {
	p = repoPlan(all, repo)
	tds, err = s.teardowns(p.doomed, "")
	return p, tds, err
}

func (s *Service) spaceTeardowns(all []Folder) (
	tds []teardown,
	err error,
) {
	for _, repo := range all {
		if repo.Kind != KindRepo {
			continue
		}
		_, found, err := s.repoTeardowns(all, repo)
		if err != nil {
			return nil, err
		}
		tds = slices.Concat(tds, found)
	}
	return tds, nil
}
