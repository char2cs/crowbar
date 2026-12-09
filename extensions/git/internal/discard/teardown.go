package discard

import "fmt"

type teardown struct {
	folder   Folder
	owned    string
	forced   bool
	reattach string
	drop     string
}

func (s *Service) teardownOf(
	folder Folder,
	dropKey string,
) (
	td teardown,
	err error,
) {
	td.folder = folder
	if folder.Path == "" {
		return td, nil
	}
	if s.deps.Ownership.Owns(folder.Path) {
		td.owned, td.forced = folder.Path, !folder.Locked
	}
	if folder.Branch == "" {
		return td, nil
	}
	defaultBranch, err := s.deps.Repos.DefaultBranch(folder.Root)
	if err != nil {
		return teardown{}, fmt.Errorf("discard: default branch of %s: %w", folder.Root, err)
	}
	if folder.Branch == defaultBranch {
		td.reattach = folder.Branch
		return td, nil
	}
	if folder.Key == dropKey && !folder.Locked {
		td.drop = folder.Branch
	}
	return td, nil
}

func (s *Service) teardowns(
	doomed []Folder,
	dropKey string,
) (
	tds []teardown,
	err error,
) {
	for _, folder := range doomed {
		td, err := s.teardownOf(folder, dropKey)
		if err != nil {
			return nil, err
		}
		tds = append(tds, td)
	}
	return tds, nil
}
