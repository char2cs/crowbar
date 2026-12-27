package pull

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

func (s *forgePoller) SweepAll(space string) error {
	folders, err := s.deps.Folders.Outline(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders: %w", err)
	}
	var repositories []string
	for _, folder := range folders {
		if folder.Kind == row.KindRepo {
			repositories = append(repositories, folder.Key)
		}
	}
	return s.spread(errand.SweepPulls, space, repositories)
}

func (s *forgePoller) Sweep(
	space string,
	key string,
) error {
	near, err := s.near(space, key)
	if err != nil {
		return err
	}
	target, found := row.ByKey(near, key)
	if !found || target.Kind != row.KindRepo {
		return s.ask(space, near, target)
	}
	survey, err := s.deps.Forge.Survey(target.Path)
	if err != nil {
		return fmt.Errorf("schedule: survey %s: %w", key, err)
	}
	return s.apply(space, near, survey)
}

func (s *forgePoller) apply(
	space string,
	near []row.Folder,
	survey pr.Survey,
) error {
	var changed, unanswered []string
	var failures []error
	for _, folder := range near {
		if !folder.Pollable() {
			continue
		}
		answer := survey.Of(folder.Branch)
		news, learnErr := s.learn(space, near, folder, answer)
		if news {
			changed = append(changed, folder.Key)
		}
		open, askErr := s.unanswered(folder, survey, answer)
		if open {
			unanswered = append(unanswered, folder.Key)
		}
		failures = append(failures, learnErr, askErr)
	}
	failures = append(failures, s.spread(errand.Look, space, changed), s.spread(errand.SweepPulls, space, unanswered))
	return errors.Join(failures...)
}

func (s *forgePoller) unanswered(
	folder row.Folder,
	survey pr.Survey,
	answer pr.Answer,
) (
	open bool,
	err error,
) {
	if answer.Answered || !survey.Answered {
		return false, nil
	}
	known, found, err := s.deps.Pulls.Load(folder.Key)
	if err != nil {
		return false, fmt.Errorf("schedule: known pull request of %s: %w", folder.Key, err)
	}
	asked := found && known.Branch == folder.Branch
	return !asked || known.Status == pr.PullOpen, nil
}
