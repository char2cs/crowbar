package place

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

const surfaceChips = "thread-header.chips"

func (s *placement) ThreadOpened(
	space string,
	thread string,
) error {
	at, found, err := s.seats.Of(space, thread)
	if err != nil || !found {
		return err
	}
	return s.pulls.Poll(space, at.Key)
}

func (s *placement) ThreadPlaced(
	space string,
	thread string,
) error {
	at, found, err := s.seats.Of(space, thread)
	if err != nil {
		return err
	}
	if !found {
		return s.release(thread)
	}
	if err = s.deps.Errands.Spread(errand.Look, space, []string{at.Key}); err != nil {
		return fmt.Errorf("schedule: show %s on %s: %w", at.Key, thread, err)
	}
	return nil
}

func (s *placement) release(thread string) error {
	target := row.Target{Kind: row.TargetThread, ID: thread}
	if err := s.deps.Decorations.Clear(target, surfaceChips); err != nil {
		return fmt.Errorf("schedule: release chips of %s: %w", thread, err)
	}
	return nil
}
