package discard

import "fmt"

type Answer struct {
	Label            string `json:"label"`
	Branch           string `json:"branch"`
	DefaultBranch    bool   `json:"defaultBranch"`
	UncommittedFiles int    `json:"uncommittedFiles"`
	UnmergedCommits  int    `json:"unmergedCommits"`
}

func (s *Service) Answer(req CountRequest) (
	answer Answer,
	err error,
) {
	all, err := s.listAll(req.Space)
	if err != nil {
		return Answer{}, err
	}
	target, err := find(all, req.Key)
	if err != nil {
		return Answer{}, err
	}
	risk, err := s.riskOf(all, target, req)
	if err != nil {
		return Answer{}, err
	}
	isDefault, err := s.isDefaultBranch(target)
	if err != nil {
		return Answer{}, err
	}
	return Answer{
		Label:            target.Label,
		Branch:           target.Branch,
		DefaultBranch:    isDefault,
		UncommittedFiles: risk.UncommittedFiles,
		UnmergedCommits:  risk.UnmergedCommits,
	}, nil
}

func (s *Service) isDefaultBranch(folder Folder) (
	isDefault bool,
	err error,
) {
	if folder.Branch == "" {
		return false, nil
	}
	defaultBranch, err := s.deps.Repos.DefaultBranch(folder.Root)
	if err != nil {
		return false, fmt.Errorf("discard: default branch of %s: %w", folder.Root, err)
	}
	return folder.Branch == defaultBranch, nil
}
