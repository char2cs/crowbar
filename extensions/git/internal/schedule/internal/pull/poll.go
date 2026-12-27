package pull

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

func (s *forgePoller) Poll(
	space string,
	key string,
) error {
	near, err := s.near(space, key)
	if err != nil {
		return err
	}
	target, _ := row.ByKey(near, key)
	return s.ask(space, near, target)
}

func (s *forgePoller) near(
	space string,
	key string,
) (
	folders []row.Folder,
	err error,
) {
	folders, err = s.deps.Folders.Near(space, key)
	if err != nil {
		return nil, fmt.Errorf("schedule: folders near %s: %w", key, err)
	}
	return folders, nil
}

func (s *forgePoller) ask(
	space string,
	near []row.Folder,
	target row.Folder,
) error {
	if !target.Pollable() {
		return nil
	}
	answer, err := s.deps.Forge.PollOnView(target.Path, target.Branch)
	if err != nil {
		return fmt.Errorf("schedule: poll %s: %w", target.Key, err)
	}
	news, err := s.learn(space, near, target, answer)
	if news {
		err = errors.Join(err, s.spread(errand.Look, space, []string{target.Key}))
	}
	return err
}

func (s *forgePoller) spread(
	event string,
	space string,
	keys []string,
) error {
	if err := s.deps.Errands.Spread(event, space, keys); err != nil {
		return fmt.Errorf("schedule: hand over %s in %s: %w", event, space, err)
	}
	return nil
}

func (s *forgePoller) learn(
	space string,
	near []row.Folder,
	target row.Folder,
	answer pr.Answer,
) (
	news bool,
	err error,
) {
	target, locked, lockErr := s.protect(space, target, answer)
	noted, noteErr := s.note(target, answer)
	moved, moveErr := s.adopt(space, near, target, answer.Pull)
	news = locked || noted
	return news || moved, errors.Join(lockErr, noteErr, moveErr)
}

func (s *forgePoller) protect(
	space string,
	target row.Folder,
	answer pr.Answer,
) (
	protected row.Folder,
	news bool,
	err error,
) {
	if target.Locked || !answer.Protected {
		return target, false, nil
	}
	target.Locked, err = s.deps.Protector.Protect(space, target)
	if err != nil {
		return target, target.Locked, fmt.Errorf("schedule: lock %s: %w", target.Key, err)
	}
	return target, target.Locked, nil
}

func (s *forgePoller) note(
	target row.Folder,
	answer pr.Answer,
) (
	news bool,
	err error,
) {
	if !answer.Answered {
		return false, nil
	}
	next := pr.Record{Branch: target.Branch, Status: answer.Status()}
	known, found, err := s.deps.Pulls.Load(target.Key)
	if err != nil {
		return false, fmt.Errorf("schedule: known pull request of %s: %w", target.Key, err)
	}
	if found && known == next {
		return false, nil
	}
	if err = s.deps.Pulls.Save(target.Key, next); err != nil {
		return false, fmt.Errorf("schedule: keep pull request of %s: %w", target.Key, err)
	}
	return known.Of(target.Branch) != next.Status, nil
}
