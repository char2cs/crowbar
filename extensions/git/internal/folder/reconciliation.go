package folder

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func (s *reconciliation) Reconcile(space string) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	var failures []error
	for _, member := range membersOf(members, folderowner.KindRepo) {
		failures = append(failures, s.reconcileRepo(space, member, treeOf(members, member)))
	}
	return errors.Join(failures...)
}

func (s *reconciliation) ReconcileRepo(
	space string,
	key string,
) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	for _, member := range membersOf(members, folderowner.KindRepo) {
		if member.Spec.Key == key {
			return s.reconcileRepo(space, member, treeOf(members, member))
		}
	}
	return nil
}

func (s *reconciliation) reconcileRepo(
	space string,
	member folderowner.Member,
	tree []folderowner.Member,
) error {
	root, found := pathOf(member)
	if !found {
		s.offerUnlisted(space, member, tree)
		return nil
	}
	verified := s.deps.Git.Verify(root)
	var denied failure.DeniedError
	if errors.As(verified, &denied) {
		s.offerUnlisted(space, member, tree)
		return nil
	}
	var missing failure.NotRepositoryError
	if verified != nil && !errors.As(verified, &missing) {
		return fmt.Errorf("folder: verify %s: %w", root, verified)
	}
	marked, err := s.markRepo(space, member, verified)
	if err != nil || verified != nil {
		s.offerUnlisted(space, folderowner.Member{Entry: marked, Owner: member.Owner}, tree)
		return err
	}
	worktrees, err := s.deps.Git.Worktrees(root)
	if err != nil {
		return fmt.Errorf("folder: worktrees %s: %w", root, err)
	}
	s.deps.Rows.OfferListed(space, marked, worktrees)
	failures := []error{s.pushIgnores(space, member)}
	for _, m := range tree {
		failures = append(failures, s.reconcileMember(space, m, worktrees))
	}
	return errors.Join(failures...)
}

func (s *reconciliation) reconcileMember(
	space string,
	m folderowner.Member,
	worktrees []repo.Worktree,
) error {
	gone, err := s.gone(m)
	if err != nil {
		s.deps.Rows.OfferListed(space, m.Entry, worktrees)
		return unlessDenied(err)
	}
	if gone {
		return s.remove(space, m)
	}
	restyled, styleErr := s.restyle(space, m, worktrees)
	s.deps.Rows.OfferListed(space, restyled, worktrees)
	return errors.Join(styleErr, s.pushIgnores(space, m))
}

func unlessDenied(err error) error {
	var denied failure.DeniedError
	if errors.As(err, &denied) {
		return nil
	}
	return err
}

func (s *reconciliation) offerUnlisted(
	space string,
	member folderowner.Member,
	tree []folderowner.Member,
) {
	s.deps.Rows.Offer(space, member.Entry)
	for _, m := range tree {
		s.deps.Rows.Offer(space, m.Entry)
	}
}

func (s *reconciliation) gone(m folderowner.Member) (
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

func (s *reconciliation) remove(
	space string,
	m folderowner.Member,
) error {
	if err := s.deps.Removals.Remove(space, m.Spec.Key); err != nil {
		return fmt.Errorf("folder: remove %s: %w", m.Spec.Key, err)
	}
	return nil
}

func membersOf(
	members []folderowner.Member,
	kind folderowner.Kind,
) (matched []folderowner.Member) {
	for _, m := range members {
		if m.Owner.Kind == kind {
			matched = append(matched, m)
		}
	}
	return matched
}

func treeOf(
	members []folderowner.Member,
	member folderowner.Member,
) (tree []folderowner.Member) {
	for _, m := range members {
		if m.Owner.Kind != folderowner.KindRepo && m.Owner.Root == member.Owner.Root {
			tree = append(tree, m)
		}
	}
	return tree
}

func removable(m folderowner.Member) bool {
	settled := m.Detached || m.Spec.State.Phase == record.PhaseReady
	return settled && m.Owner.Kind == folderowner.KindWorktree
}

func (s *reconciliation) markRepo(
	space string,
	member folderowner.Member,
	verified error,
) (
	marked store.Entry,
	err error,
) {
	var missing failure.NotRepositoryError
	broken := errors.As(verified, &missing)
	mark := func(
		next record.Spec,
	) (
		record.Spec,
		error,
	) {
		switch {
		case broken:
			next.State = record.State{Phase: record.PhaseFailed, Detail: failure.NotRepositoryReason}
		case next.State == record.State{Phase: record.PhaseFailed, Detail: failure.NotRepositoryReason}:
			next.State = record.State{Phase: record.PhaseReady}
		}
		return next, nil
	}
	return s.apply(space, member.Entry, mark, func() error { return nil })
}

func (s *reconciliation) Refresh(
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
	targets := []folderowner.Member{source}
	if source.Owner.Kind == folderowner.KindRepo {
		targets = append(targets, treeOf(members, source)...)
	}
	placed, failures := s.refreshPlaced(space, targets)
	current := members
	if len(placed) > 0 {
		if current, err = s.members(space); err != nil {
			return errors.Join(append(failures, err)...)
		}
	}
	worktrees, err := s.deps.Git.Worktrees(source.Owner.Root)
	if err != nil {
		return errors.Join(append(failures, fmt.Errorf("folder: worktrees %s: %w", source.Owner.Root, err))...)
	}
	for _, target := range targets {
		failures = append(failures, s.show(space, target, current, worktrees))
	}
	return errors.Join(failures...)
}

func (s *reconciliation) refreshPlaced(
	space string,
	targets []folderowner.Member,
) (
	placed []store.Entry,
	failures []error,
) {
	for _, target := range targets {
		if _, found := pathOf(target); !found {
			continue
		}
		failures = append(failures, s.pushIgnores(space, target))
		placed = append(placed, target.Entry)
	}
	if len(placed) == 0 {
		return nil, failures
	}
	return placed, append(failures, s.deps.Refresher.Refresh(space, placed...))
}

func (s *reconciliation) show(
	space string,
	target folderowner.Member,
	current []folderowner.Member,
	worktrees []repo.Worktree,
) (
	err error,
) {
	if _, placed := pathOf(target); !placed {
		restyled, err := s.restyle(space, target, worktrees)
		s.deps.Rows.OfferListed(space, restyled, worktrees)
		return err
	}
	held, found := find(current, target.Spec.Key)
	if !found {
		return nil
	}
	shown := held.Entry
	if held.Owner.Kind != folderowner.KindRepo {
		shown, err = s.restyle(space, held, worktrees)
	}
	s.deps.Rows.OfferListed(space, shown, worktrees)
	return err
}

func find(
	members []folderowner.Member,
	key string,
) (
	found folderowner.Member,
	ok bool,
) {
	for _, m := range members {
		if m.Spec.Key == key {
			return m, true
		}
	}
	return folderowner.Member{}, false
}

const maxApplyAttempts = 8

type reconciliation struct {
	deps Deps
}

func New(deps Deps) Service {
	return &reconciliation{deps: deps}
}

func (s *reconciliation) members(space string) (
	members []folderowner.Member,
	err error,
) {
	listed, err := s.deps.Listing.List(space)
	if err != nil {
		return nil, fmt.Errorf("folder: list: %w", err)
	}
	for _, folder := range listed {
		owner, found := folderowner.ParseKey(folder.Spec.Key)
		if found {
			members = append(members, folderowner.Member{Entry: folder, Owner: owner})
		}
	}
	return members, nil
}

func (s *reconciliation) apply(
	space string,
	current store.Entry,
	change func(record.Spec) (record.Spec, error),
	reread func() error,
) (
	applied store.Entry,
	err error,
) {
	for range maxApplyAttempts {
		applied, err = s.attempt(space, current, change)
		var conflict failure.ConflictError
		if !errors.As(err, &conflict) {
			return applied, err
		}
		members, listErr := s.members(space)
		if listErr != nil {
			return current, listErr
		}
		moved, found := find(members, current.Spec.Key)
		if !found {
			return current, nil
		}
		if readErr := reread(); readErr != nil {
			return current, readErr
		}
		current = moved.Entry
	}
	return current, err
}

func (s *reconciliation) attempt(
	space string,
	current store.Entry,
	change func(record.Spec) (record.Spec, error),
) (
	applied store.Entry,
	err error,
) {
	next, err := change(current.Spec)
	if err != nil || reflect.DeepEqual(current.Spec, next) {
		return current, err
	}
	applied, err = s.deps.Upserts.Upsert(space, next, current.Rev)
	if err != nil {
		return current, fmt.Errorf("folder: upsert %s: %w", next.Key, err)
	}
	return applied, nil
}

func (s *reconciliation) pushIgnores(
	space string,
	m folderowner.Member,
) error {
	root, found := pathOf(m)
	if !found || m.Owner.Kind == folderowner.KindPlaceholder {
		return nil
	}
	patterns, err := s.patternsOf(m, root)
	if err != nil {
		return fmt.Errorf("folder: ignore files %s: %w", root, err)
	}
	err = s.deps.Patterns.SetIgnorePatterns(space, m.Spec.Key, patterns)
	var refused failure.RefusedError
	if errors.As(err, &refused) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("folder: ignore patterns %s: %w", m.Spec.Key, err)
	}
	return nil
}

func (s *reconciliation) patternsOf(
	m folderowner.Member,
	root string,
) (
	patterns []string,
	err error,
) {
	if m.Owner.Kind == folderowner.KindRepo {
		return repo.CollectRepo(s.deps.Files, root)
	}
	return repo.CollectCheckout(s.deps.Files, root)
}
