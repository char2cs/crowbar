package schedule

import (
	"errors"
	"fmt"
)

func (s *Service) pollForge(space string) error {
	folders, err := s.deps.Folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders: %w", err)
	}
	var failures []error
	for _, folder := range folders {
		if isPollable(folder) {
			failures = append(failures, s.poll(space, folders, folder))
		}
	}
	return errors.Join(failures...)
}

func isPollable(folder Folder) bool {
	return folder.Kind == KindWorktree && folder.Path != "" && folder.Branch != ""
}
