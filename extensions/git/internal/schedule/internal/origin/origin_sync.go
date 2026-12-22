package origin

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

const remotePrefix = "origin/"

func (s *originSyncer) roots(
	space string,
) (
	roots []row.Folder,
	err error,
) {
	folders, err := s.deps.Folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("schedule: list folders: %w", err)
	}
	for _, folder := range folders {
		if pull.IsPollable(folder) && !pull.HasWorktreeParent(folders, folder) {
			roots = append(roots, folder)
		}
	}
	return roots, nil
}

func (s *originSyncer) fetchRoot(root row.Folder) bool {
	if err := s.deps.Git.Fetch(root.Path, root.Branch); err != nil {
		s.deps.Logger.Debug("schedule: fetch " + root.Branch + ": " + err.Error())
		return false
	}
	return true
}

func (s *originSyncer) FetchOrigin(space string) error {
	roots, err := s.roots(space)
	if err != nil {
		return err
	}
	for _, root := range roots {
		s.fetchRoot(root)
	}
	return nil
}

func (s *originSyncer) fetchAndAdvanceOrigin(space string) error {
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

func isIdleLocked(root row.Folder) bool {
	return root.Locked && !root.Busy
}

func (s *originSyncer) advanceRoot(root row.Folder) {
	err := s.deps.Git.FastForward(root.Path, remotePrefix+root.Branch)
	var dirty remote.DirtyTreeError
	switch {
	case err == nil:
	case errors.As(err, &dirty):
		s.deps.Logger.Debug("schedule: locked root has local changes; leaving it where it is: " + root.Branch)
	default:
		s.deps.Logger.Warn("schedule: could not fast-forward locked root " + root.Branch + ": " + err.Error())
	}
}

func (s *originSyncer) SpaceOpened(space string) error {
	return s.fetchAndAdvanceOrigin(space)
}
