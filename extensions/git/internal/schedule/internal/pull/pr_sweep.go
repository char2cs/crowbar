package pull

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

const surfaceChips = "thread-header.chips"

func (s *Puller) SweepPulls(space string) error {
	folders, err := s.deps.Folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders: %w", err)
	}
	var failures []error
	for _, folder := range folders {
		failures = append(failures, s.sweepOne(space, folders, folder))
	}
	return errors.Join(failures...)
}

func (s *Puller) sweepOne(
	space string,
	all []row.Folder,
	folder row.Folder,
) error {
	if !IsPollable(folder) {
		return nil
	}
	shown, err := s.ShowsOpenPull(folder.Key)
	if err != nil || !shown {
		return err
	}
	return s.Poll(space, all, folder)
}

func (s *Puller) ShowsOpenPull(folder string) (
	shown bool,
	err error,
) {
	ids, err := s.deps.Threads.List(folder)
	if err != nil {
		return false, fmt.Errorf("schedule: list threads of %s: %w", folder, err)
	}
	for _, id := range ids {
		target := row.Target{Kind: row.TargetThread, ID: id}
		if isOpenPull(s.deps.Decorations.Get(target, surfaceChips)) {
			return true, nil
		}
	}
	return false, nil
}

func isOpenPull(items []badge.Decoration) bool {
	for _, item := range items {
		if item.Chip.ShowsOpenPull() {
			return true
		}
	}
	return false
}
