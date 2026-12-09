package folder

import (
	"errors"
	"fmt"
)

func (s *Service) Refresh(
	space string,
	key string,
) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	source, found := find(members, key)
	if !found {
		return nil
	}
	worktrees, err := s.deps.Git.Worktrees(source.owner.Root)
	if err != nil {
		return fmt.Errorf("folder: worktrees %s: %w", source.owner.Root, err)
	}
	targets := []member{source}
	if source.owner.Kind == KindRepo {
		targets = append(targets, treeOf(members, source)...)
	}
	var failures []error
	for _, target := range targets {
		failures = append(failures, s.refreshOne(space, target, worktrees))
	}
	return errors.Join(failures...)
}

func (s *Service) refreshOne(
	space string,
	m member,
	worktrees []Worktree,
) error {
	if _, found := pathOf(m); !found {
		return s.restyle(space, m, worktrees)
	}
	failures := []error{s.pushIgnores(space, m)}
	if m.owner.Kind != KindRepo {
		failures = append(failures, s.restyle(space, m, worktrees))
	}
	failures = append(failures, s.deps.Refresher.Refresh(space, m.Stored))
	return errors.Join(failures...)
}

func find(
	members []member,
	key string,
) (
	found member,
	ok bool,
) {
	for _, m := range members {
		if m.Spec.Key == key {
			return m, true
		}
	}
	return member{}, false
}
