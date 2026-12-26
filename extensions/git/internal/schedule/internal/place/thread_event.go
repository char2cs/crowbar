package place

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
)

func (s *placement) ThreadOpened(
	space string,
	thread string,
) error {
	found, ok, err := s.ownerOf(space, thread)
	skipped := !ok || !pull.IsPollable(found.folder)
	if err != nil || skipped {
		return err
	}
	return s.pulls.Poll(space, found.all, found.folder)
}

func (s *placement) ThreadCreated(
	space string,
	thread string,
) error {
	return s.placeChips(space, thread)
}

func (s *placement) ThreadMoved(
	space string,
	thread string,
) error {
	return s.placeChips(space, thread)
}

func (s *placement) placeChips(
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

func (s *placement) release(thread string) error {
	if err := s.deps.Chips.Release(thread); err != nil {
		return fmt.Errorf("schedule: release chips of %s: %w", thread, err)
	}
	return nil
}
