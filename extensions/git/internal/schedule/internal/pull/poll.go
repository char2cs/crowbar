package pull

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

func (s *Puller) Poll(
	space string,
	all []row.Folder,
	target row.Folder,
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

func (s *Puller) pushPull(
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
	case pr.PullOpen, pr.PullMerged, pr.PullClosed:
		return pull
	default:
		return pr.PullNone
	}
}
