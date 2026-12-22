package pull

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

func (s *forgePoller) Poll(
	space string,
	all []row.Folder,
	target row.Folder,
) error {
	request, protected, err := s.deps.Forge.PollOnView(target.Path, target.Branch)
	if err != nil {
		return fmt.Errorf("schedule: poll %s: %w", target.Key, err)
	}
	if protected {
		if target.Locked, err = s.deps.Protector.Protect(space, target); err != nil {
			return fmt.Errorf("schedule: lock %s: %w", target.Key, err)
		}
	}
	return errors.Join(
		s.pushPull(space, target.Key, pullOf(request)),
		s.adopt(space, all, target, request),
	)
}

func (s *forgePoller) pushPull(
	space string,
	key string,
	pull pr.Pull,
) error {
	if err := s.deps.Chips.Pull(space, key, pull); err != nil {
		return fmt.Errorf("schedule: chips of %s: %w", key, err)
	}
	return nil
}

func pullOf(request *pr.PullRequest) pr.Pull {
	if request == nil {
		return pr.PullNone
	}
	switch pull := pr.Pull(request.Status); pull {
	case pr.PullNone, pr.PullOpen, pr.PullMerged, pr.PullClosed:
		return pull
	default:
		return pr.PullNone
	}
}
