package schedule

import (
	"errors"
	"fmt"
)

const remotePrefix = "origin/"

func (s *Service) roots(
	space string,
) (
	roots []Folder,
	err error,
) {
	folders, err := s.deps.Folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("schedule: list folders: %w", err)
	}
	for _, folder := range folders {
		if isPollable(folder) && !hasWorktreeParent(folders, folder) {
			roots = append(roots, folder)
		}
	}
	return roots, nil
}

func (s *Service) fetchRoot(root Folder) bool {
	if err := s.deps.Git.Fetch(root.Path, root.Branch); err != nil {
		s.deps.Logger.Debug("schedule: fetch " + root.Branch + ": " + err.Error())
		return false
	}
	return true
}

func (s *Service) fetchOrigin(space string) error {
	roots, err := s.roots(space)
	if err != nil {
		return err
	}
	for _, root := range roots {
		s.fetchRoot(root)
	}
	return nil
}

func (s *Service) fetchAndAdvanceOrigin(space string) error {
	roots, err := s.roots(space)
	if err != nil {
		return err
	}
	for _, root := range roots {
		fetched := s.fetchRoot(root)
		if fetched && isIdleLocked(root) {
			s.advanceRoot(root)
		}
	}
	return nil
}

func isIdleLocked(root Folder) bool {
	return root.Locked && !root.Busy
}

func (s *Service) advanceRoot(root Folder) {
	err := s.deps.Git.FastForward(root.Path, remotePrefix+root.Branch)
	var dirty DirtyTreeError
	switch {
	case err == nil:
	case errors.As(err, &dirty):
		s.deps.Logger.Debug("schedule: locked root has local changes; leaving it where it is: " + root.Branch)
	default:
		s.deps.Logger.Warn("schedule: could not fast-forward locked root " + root.Branch + ": " + err.Error())
	}
}

func (s *Service) SpaceOpened(space string) error {
	return s.fetchAndAdvanceOrigin(space)
}
