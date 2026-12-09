package discard

func (s *Service) WorkAtRisk(req CountRequest) (
	total Risk,
	err error,
) {
	all, err := s.listAll(req.Space)
	if err != nil {
		return Risk{}, err
	}
	target, err := find(all, req.Key)
	if err != nil {
		return Risk{}, err
	}
	return s.riskOf(all, target, req)
}

func (s *Service) riskOf(
	all []Folder,
	target Folder,
	req CountRequest,
) (
	total Risk,
	err error,
) {
	tds, err := s.countedTeardowns(all, target, req)
	if err != nil {
		return Risk{}, err
	}
	risks, err := s.assess(tds)
	if err != nil {
		return Risk{}, err
	}
	return WorkAtRiskError{Risks: risks}.Total(), nil
}

func (s *Service) countedTeardowns(
	all []Folder,
	target Folder,
	req CountRequest,
) (
	tds []teardown,
	err error,
) {
	if target.Kind == KindRepo {
		_, tds, err = s.repoTeardowns(all, target)
		return tds, err
	}
	p, err := discardPlan(all, req.Key)
	if err != nil {
		return nil, err
	}
	return s.teardowns(p.doomed, Request{Key: req.Key, DropBranch: req.DropBranch}.dropKey())
}
