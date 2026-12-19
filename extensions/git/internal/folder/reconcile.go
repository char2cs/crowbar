package folder

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
)

func (s *Service) Reconcile(space string) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	var failures []error
	for _, repo := range membersOf(members, owner.KindRepo) {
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
	for _, repo := range membersOf(members, owner.KindRepo) {
		if repo.Spec.Key == key {
			return s.reconcileRepo(space, repo, treeOf(members, repo))
		}
	}
	return nil
}

func (s *Service) reconcileRepo(
	space string,
	repo owner.Member,
	tree []owner.Member,
) error {
	root, found := pathOf(repo)
	if !found {
		return nil
	}
	verified := s.deps.Git.Verify(root)
	var denied failure.DeniedError
	if errors.As(verified, &denied) {
		return nil
	}
	var missing failure.NotRepositoryError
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
	m owner.Member,
	worktrees []repo.Worktree,
) error {
	gone, err := s.gone(m)
	var denied failure.DeniedError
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

func (s *Service) gone(m owner.Member) (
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
	m owner.Member,
) error {
	if err := s.deps.Removals.Remove(space, m.Spec.Key); err != nil {
		return fmt.Errorf("folder: remove %s: %w", m.Spec.Key, err)
	}
	return nil
}

func membersOf(
	members []owner.Member,
	kind owner.Kind,
) (matched []owner.Member) {
	for _, m := range members {
		if m.Owner.Kind == kind {
			matched = append(matched, m)
		}
	}
	return matched
}

func treeOf(
	members []owner.Member,
	repo owner.Member,
) (tree []owner.Member) {
	for _, m := range members {
		if m.Owner.Kind != owner.KindRepo && m.Owner.Root == repo.Owner.Root {
			tree = append(tree, m)
		}
	}
	return tree
}

func removable(m owner.Member) bool {
	settled := m.Detached || m.Spec.State.Phase == record.PhaseReady
	return settled && m.Owner.Kind == owner.KindWorktree
}

const notRepositoryReason = "not a git repository"

func (s *Service) markRepo(
	space string,
	repo owner.Member,
	verified error,
) error {
	next := repo.Spec
	var missing failure.NotRepositoryError
	switch {
	case errors.As(verified, &missing):
		next.State = record.State{Phase: record.PhaseFailed, Detail: notRepositoryReason}
	case next.State == record.State{Phase: record.PhaseFailed, Detail: notRepositoryReason}:
		next.State = record.State{Phase: record.PhaseReady}
	}
	return s.apply(space, repo.Stored, next)
}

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
	worktrees, err := s.deps.Git.Worktrees(source.Owner.Root)
	if err != nil {
		return fmt.Errorf("folder: worktrees %s: %w", source.Owner.Root, err)
	}
	targets := []owner.Member{source}
	if source.Owner.Kind == owner.KindRepo {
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
	m owner.Member,
	worktrees []repo.Worktree,
) error {
	if _, found := pathOf(m); !found {
		return s.restyle(space, m, worktrees)
	}
	failures := []error{s.pushIgnores(space, m)}
	if m.Owner.Kind != owner.KindRepo {
		failures = append(failures, s.restyle(space, m, worktrees))
	}
	failures = append(failures, s.deps.Refresher.Refresh(space, m.Stored))
	return errors.Join(failures...)
}

func find(
	members []owner.Member,
	key string,
) (
	found owner.Member,
	ok bool,
) {
	for _, m := range members {
		if m.Spec.Key == key {
			return m, true
		}
	}
	return owner.Member{}, false
}
