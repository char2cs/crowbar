package origin

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

const remotePrefix = "origin/"

func (s *originSyncer) CatchUpAll(space string) error {
	folders, err := s.deps.Folders.Outline(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders: %w", err)
	}
	var roots []string
	for _, folder := range folders {
		_, nested := row.ParentOf(folders, folder)
		if isLockedCheckout(folder) && !nested {
			roots = append(roots, folder.Key)
		}
	}
	if err = s.deps.Errands.Spread(errand.CatchUp, space, roots); err != nil {
		return fmt.Errorf("schedule: hand over the roots of %s: %w", space, err)
	}
	return nil
}

func isLockedCheckout(folder row.Folder) bool {
	return folder.Locked && folder.Kind == row.KindWorktree
}

func (s *originSyncer) CatchUp(
	space string,
	key string,
) error {
	near, err := s.deps.Folders.Near(space, key)
	if err != nil {
		return fmt.Errorf("schedule: folders near %s: %w", key, err)
	}
	root, _ := row.ByKey(near, key)
	fetched := s.fetch(root)
	if fetched && isIdleLocked(root) {
		s.advance(root)
	}
	return nil
}

func (s *originSyncer) Follow(
	space string,
	thread string,
) error {
	at, found, err := s.seats.Of(space, thread)
	if err != nil || !found {
		return err
	}
	near, err := s.deps.Folders.Near(space, at.Key)
	if err != nil {
		return fmt.Errorf("schedule: folders near %s: %w", at.Key, err)
	}
	target, _ := row.ByKey(near, at.Key)
	s.fetch(row.RootOf(near, target))
	return nil
}

func (s *originSyncer) fetch(root row.Folder) bool {
	if !root.Pollable() {
		return false
	}
	if err := s.deps.Git.Fetch(root.Path, root.Branch); err != nil {
		s.deps.Logger.Debug("schedule: fetch " + root.Branch + ": " + err.Error())
		return false
	}
	return true
}

func isIdleLocked(root row.Folder) bool {
	return root.Locked && !root.Busy
}

func (s *originSyncer) advance(root row.Folder) {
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
