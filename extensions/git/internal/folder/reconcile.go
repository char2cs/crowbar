package folder

import (
	"errors"
	"fmt"
)

func (s *Service) Reconcile(space string) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	var failures []error
	for _, repo := range membersOf(members, KindRepo) {
		failures = append(failures, s.reconcileRepo(space, repo, treeOf(members, repo)))
	}
	return errors.Join(failures...)
}

func (s *Service) ReconcileRepo(
	space string,
	key string,
) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	for _, repo := range membersOf(members, KindRepo) {
		if repo.Spec.Key == key {
			return s.reconcileRepo(space, repo, treeOf(members, repo))
		}
	}
	return nil
}

func (s *Service) reconcileRepo(
	space string,
	repo member,
	tree []member,
) error {
	root, found := pathOf(repo)
	if !found {
		return nil
	}
	verified := s.deps.Git.Verify(root)
	var denied DeniedError
	if errors.As(verified, &denied) {
		return nil
	}
	var missing NotRepositoryError
	if verified != nil && !errors.As(verified, &missing) {
		return fmt.Errorf("folder: verify %s: %w", root, verified)
	}
	if err := s.markRepo(space, repo, verified); err != nil || verified != nil {
		return err
	}
	worktrees, err := s.deps.Git.Worktrees(root)
	if err != nil {
		return fmt.Errorf("folder: worktrees %s: %w", root, err)
	}
	failures := []error{s.pushIgnores(space, repo)}
	for _, m := range tree {
		failures = append(failures, s.reconcileMember(space, m, worktrees))
	}
	return errors.Join(failures...)
}

func (s *Service) reconcileMember(
	space string,
	m member,
	worktrees []Worktree,
) error {
	gone, err := s.gone(m)
	var denied DeniedError
	if errors.As(err, &denied) {
		return nil
	}
	if err != nil {
		return err
	}
	if gone {
		return s.remove(space, m)
	}
	return errors.Join(s.restyle(space, m, worktrees), s.pushIgnores(space, m))
}

func (s *Service) gone(m member) (
	gone bool,
	err error,
) {
	path, found := pathOf(m)
	if !found || !removable(m) {
		return false, nil
	}
	exists, err := s.deps.Paths.Exists(path)
	if err != nil {
		return false, fmt.Errorf("folder: stat %s: %w", path, err)
	}
	return !exists, nil
}

func (s *Service) remove(
	space string,
	m member,
) error {
	if err := s.deps.Removals.Remove(space, m.Spec.Key); err != nil {
		return fmt.Errorf("folder: remove %s: %w", m.Spec.Key, err)
	}
	return nil
}

func membersOf(
	members []member,
	kind Kind,
) (matched []member) {
	for _, m := range members {
		if m.owner.Kind == kind {
			matched = append(matched, m)
		}
	}
	return matched
}

func treeOf(
	members []member,
	repo member,
) (tree []member) {
	for _, m := range members {
		if m.owner.Kind != KindRepo && m.owner.Root == repo.owner.Root {
			tree = append(tree, m)
		}
	}
	return tree
}

func removable(m member) bool {
	settled := m.Detached || m.Spec.State.Phase == PhaseReady
	return settled && m.owner.Kind == KindWorktree
}

const notRepositoryReason = "not a git repository"

func (s *Service) markRepo(
	space string,
	repo member,
	verified error,
) error {
	next := repo.Spec
	var missing NotRepositoryError
	switch {
	case errors.As(verified, &missing):
		next.State = State{Phase: PhaseFailed, Detail: notRepositoryReason}
	case next.State == State{Phase: PhaseFailed, Detail: notRepositoryReason}:
		next.State = State{Phase: PhaseReady}
	}
	return s.apply(space, repo.Stored, next)
}
