package discard

import "fmt"

const (
	operationKind  = "git.discard"
	operationLabel = "Discard worktree"
)

func (s *Service) Discard(req Request) error {
	all, err := s.listAll(req.Space)
	if err != nil {
		return err
	}
	p, err := discardPlan(all, req.Key)
	if err != nil {
		return err
	}
	if err = s.refuseWorking(p.scope); err != nil {
		return err
	}
	if err = refuseBusy(p.scope); err != nil {
		return err
	}
	tds, err := s.teardowns(p.doomed, req.dropKey())
	if err != nil {
		return err
	}
	if req.unchecked() || !hasCheck(tds) {
		return s.execute(req.Space, p, tds)
	}
	return s.checkedDiscard(req, p, tds)
}

func (s *Service) checkedDiscard(
	req Request,
	p plan,
	tds []teardown,
) error {
	if err := s.refuseLoss(tds); err != nil {
		return err
	}
	operation, err := s.deps.Operations.Start(operationKind, operationLabel, req.Key)
	if err != nil {
		return fmt.Errorf("discard: start operation: %w", err)
	}
	operation.SaveState(checkedJSON)
	cause := s.execute(req.Space, p, tds)
	if finishErr := operation.Finish(cause); finishErr != nil {
		s.deps.Logger.Warn("discard: finish operation (continuing): " + finishErr.Error())
	}
	return cause
}

func (s *Service) execute(
	space string,
	p plan,
	tds []teardown,
) error {
	if err := s.reparentSurvivors(space, p); err != nil {
		return err
	}
	for _, td := range tds {
		if err := s.tearDown(space, td); err != nil {
			return err
		}
	}
	return nil
}
