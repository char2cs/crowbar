package schedule

import (
	"errors"
	"fmt"
)

func (s *Service) poll(
	space string,
	all []Folder,
	target Folder,
) error {
	request, err := s.deps.Forge.PollOnView(target.Path, target.Branch)
	if err != nil {
		return fmt.Errorf("schedule: poll %s: %w", target.Key, err)
	}
	return errors.Join(
		s.pushPull(space, target.Key, pullOf(request)),
		s.adopt(space, all, target, request),
	)
}

func (s *Service) pushPull(
	space string,
	key string,
	pull Pull,
) error {
	if err := s.deps.Chips.Pull(space, key, pull); err != nil {
		return fmt.Errorf("schedule: chips of %s: %w", key, err)
	}
	return nil
}

func pullOf(request *PullRequest) Pull {
	if request == nil {
		return PullNone
	}
	switch pull := Pull(request.Status); pull {
	case PullOpen, PullMerged, PullClosed:
		return pull
	default:
		return PullNone
	}
}
