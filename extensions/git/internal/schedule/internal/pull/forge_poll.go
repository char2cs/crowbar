package pull

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

func (s *Puller) PollForge(space string) error {
	folders, err := s.deps.Folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders: %w", err)
	}
	var failures []error
	for _, folder := range folders {
		if IsPollable(folder) {
			failures = append(failures, s.Poll(space, folders, folder))
		}
	}
	return errors.Join(failures...)
}

func IsPollable(folder row.Folder) bool {
	return folder.Kind == row.KindWorktree && folder.Path != "" && folder.Branch != ""
}
