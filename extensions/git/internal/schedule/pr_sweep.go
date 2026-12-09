package schedule

import (
	"errors"
	"fmt"
)

const surfaceChips = "thread-header.chips"

func (s *Service) sweepPulls(space string) error {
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

func (s *Service) sweepOne(
	space string,
	all []Folder,
	folder Folder,
) error {
	if !isPollable(folder) {
		return nil
	}
	shown, err := s.showsOpenPull(folder.Key)
	if err != nil || !shown {
		return err
	}
	return s.poll(space, all, folder)
}

func (s *Service) showsOpenPull(folder string) (
	shown bool,
	err error,
) {
	ids, err := s.deps.Threads.List(folder)
	if err != nil {
		return false, fmt.Errorf("schedule: list threads of %s: %w", folder, err)
	}
	for _, id := range ids {
		target := Target{Kind: TargetThread, ID: id}
		if isOpenPull(s.deps.Decorations.Get(target, surfaceChips)) {
			return true, nil
		}
	}
	return false, nil
}

func isOpenPull(items []Decoration) bool {
	for _, item := range items {
		if item.Chip.showsOpenPull() {
			return true
		}
	}
	return false
}
