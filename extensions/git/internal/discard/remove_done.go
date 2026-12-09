package discard

func (s *Service) RemoveDone(req RepoRequest) error {
	all, repo, err := s.repoOf(req)
	if err != nil {
		return err
	}
	p, tds, err := s.repoTeardowns(all, repo)
	if err != nil {
		return err
	}
	if err = s.refuseWorking(p.scope); err != nil {
		return err
	}
	if err = refuseBusy(p.scope); err != nil {
		return err
	}
	if req.Consent != ConsentDiscard {
		if err = s.refuseLoss(tds); err != nil {
			return err
		}
	}
	return s.removeRepo(req.Space, repo, tds)
}
