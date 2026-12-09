package discard

import (
	"fmt"
	"slices"
)

func (s *Service) assess(tds []teardown) (
	risks []BranchRisk,
	err error,
) {
	for _, td := range tds {
		risk, err := s.assessOne(td)
		if err != nil {
			return nil, err
		}
		if risk.Lost() {
			risks = append(risks, BranchRisk{Branch: td.folder.Branch, Risk: risk})
		}
	}
	return risks, nil
}

func (s *Service) assessOne(td teardown) (
	risk Risk,
	err error,
) {
	if !td.checks() {
		return Risk{}, nil
	}
	risk, err = s.deps.Risks.Assess(RiskQuery{
		Repo:       td.folder.Root,
		Worktree:   td.owned,
		Forced:     td.forced,
		DropBranch: td.drop,
	})
	if err != nil {
		return Risk{}, fmt.Errorf("discard: work at risk of %s: %w", td.folder.Key, err)
	}
	return risk, nil
}

func (s *Service) refuseLoss(tds []teardown) error {
	risks, err := s.assess(tds)
	if err != nil {
		return err
	}
	if len(risks) > 0 {
		return WorkAtRiskError{Risks: risks}
	}
	return nil
}

func hasCheck(tds []teardown) bool {
	return slices.ContainsFunc(tds, teardown.checks)
}

func (td teardown) checks() bool {
	return td.owned != "" || td.drop != ""
}
