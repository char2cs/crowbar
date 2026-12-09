package schedule

import (
	"errors"
	"fmt"
)

const remotePrefix = "origin/"

func (s *Service) syncOrigin(
	space string,
	mode advance,
) error {
	folders, err := s.deps.Folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders: %w", err)
	}
	for _, folder := range folders {
		if isPollable(folder) && !hasWorktreeParent(folders, folder) {
			s.syncRoot(folder, mode)
		}
	}
	return nil
}

func (s *Service) syncRoot(
	root Folder,
	mode advance,
) {
	if err := s.deps.Git.Fetch(root.Path, root.Branch); err != nil {
		s.deps.Logger.Debug("schedule: fetch " + root.Branch + ": " + err.Error())
		return
	}
	idle := root.Locked && !root.Busy
	if mode == fetchAndAdvance && idle {
		s.advanceRoot(root)
	}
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
	return s.syncOrigin(space, fetchAndAdvance)
}
