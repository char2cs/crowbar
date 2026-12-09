package discard

import (
	"fmt"
	"slices"
)

func (s *Service) refuseWorking(scope []Folder) error {
	for _, folder := range scope {
		if folder.Kind == KindUser {
			continue
		}
		threads, err := s.deps.Threads.List(folder.Key)
		if err != nil {
			return fmt.Errorf("discard: list threads of %s: %w", folder.Key, err)
		}
		if slices.ContainsFunc(threads, isRunning) {
			return ErrWorking
		}
	}
	return nil
}

func isRunning(thread Thread) bool {
	return thread.Running
}

func refuseBusy(scope []Folder) error {
	for _, folder := range scope {
		if folder.Busy {
			return BusyError{Key: folder.Key}
		}
	}
	return nil
}
