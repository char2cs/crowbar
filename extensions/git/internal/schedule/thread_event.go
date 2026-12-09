package schedule

import "fmt"

func (s *Service) ThreadOpened(
	space string,
	thread string,
) error {
	found, ok, err := s.ownerOf(space, thread)
	skipped := !ok || !isPollable(found.folder)
	if err != nil || skipped {
		return err
	}
	return s.poll(space, found.all, found.folder)
}

func (s *Service) ThreadCreated(
	space string,
	thread string,
) error {
	return s.placeChips(space, thread)
}

func (s *Service) ThreadMoved(
	space string,
	thread string,
) error {
	return s.placeChips(space, thread)
}

func (s *Service) placeChips(
	space string,
	thread string,
) error {
	found, ok, err := s.ownerOf(space, thread)
	if err != nil {
		return err
	}
	if !ok {
		return s.release(thread)
	}
	if err = s.deps.Chips.Set(space, found.folder.Key, []string{thread}); err != nil {
		return fmt.Errorf("schedule: set chips of %s: %w", thread, err)
	}
	return nil
}

func (s *Service) release(thread string) error {
	if err := s.deps.Chips.Release(thread); err != nil {
		return fmt.Errorf("schedule: release chips of %s: %w", thread, err)
	}
	return nil
}
