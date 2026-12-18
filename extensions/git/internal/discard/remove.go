package discard

func (s *Service) Remove(req RepoRequest) error {
	all, repo, err := s.folderOf(req)
	if err != nil {
		return err
	}
	if repo.Kind != KindRepo {
		return nil
	}
	if err = refuseBusy(all); err != nil {
		return err
	}
	if req.Consent != ConsentDiscard {
		if err = s.refuseSpaceLoss(all); err != nil {
			return err
		}
	}
	_, tds, err := s.repoTeardowns(all, repo)
	if err != nil {
		return err
	}
	return s.removeRepo(req.Space, repo, tds)
}

func (s *Service) refuseSpaceLoss(all []Folder) error {
	tds, err := s.spaceTeardowns(all)
	if err != nil {
		return err
	}
	return s.refuseLoss(tds)
}
