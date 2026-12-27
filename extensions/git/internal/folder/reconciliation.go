package folder

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func (s *reconciliation) look(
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
	if source.Owner.Kind == folderowner.KindRepo {
		return s.lookAtRepo(space, source, treeOf(members, source))
	}
	repository, held := find(members, folderowner.RepoKey(source.Owner.Root))
	if held && repository.Spec.State == notRepository() {
		s.deps.Rows.Offer(space, source.Entry)
		return nil
	}
	_, _, err = s.refreshRow(space, members, source)
	return err
}

func (s *reconciliation) lookAtRepo(
	space string,
	member folderowner.Member,
	tree []folderowner.Member,
) error {
	root, found := pathOf(member)
	if !found {
		s.deps.Rows.Offer(space, member.Entry)
		return nil
	}
	verified := s.deps.Git.Verify(root)
	var denied failure.DeniedError
	if errors.As(verified, &denied) {
		s.deps.Rows.Offer(space, member.Entry)
		return nil
	}
	var missing failure.NotRepositoryError
	if verified != nil && !errors.As(verified, &missing) {
		return fmt.Errorf("folder: verify %s: %w", root, verified)
	}
	marked, err := s.markRepo(space, member, verified)
	if marked.Spec.State != member.Spec.State {
		err = errors.Join(err, s.handOver(space, tree))
	}
	if err != nil || verified != nil {
		s.deps.Rows.Offer(space, marked)
		return err
	}
	member.Entry = marked
	worktrees, listed, refreshErr := s.refreshRow(space, append(tree, member), member)
	if !listed {
		return refreshErr
	}
	return errors.Join(refreshErr, s.followMoves(space, member, tree, worktrees))
}

func (s *reconciliation) followMoves(
	space string,
	member folderowner.Member,
	tree []folderowner.Member,
	worktrees []repo.Worktree,
) error {
	moved, err := s.deps.Drift.Moved(member, tree, worktrees)
	if err != nil {
		return fmt.Errorf("folder: moves in %s: %w", member.Owner.Root, err)
	}
	return s.spread(space, moved)
}

func unlessDenied(err error) error {
	var denied failure.DeniedError
	if errors.As(err, &denied) {
		return nil
	}
	return err
}

func (s *reconciliation) gone(
	m folderowner.Member,
	worktrees []repo.Worktree,
) (
	gone bool,
	err error,
) {
	path, found := pathOf(m)
	kept := !found || !removable(m)
	if kept || vouched(worktrees, path) {
		return false, nil
	}
	exists, err := s.deps.Paths.Exists(path)
	if err != nil {
		return false, fmt.Errorf("folder: stat %s: %w", path, err)
	}
	return !exists, nil
}

func vouched(
	worktrees []repo.Worktree,
	path string,
) bool {
	return slices.ContainsFunc(worktrees, func(listed repo.Worktree) bool {
		intact := !listed.Prunable && !listed.Locked
		return listed.Path == path && intact
	})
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
			next.State = notRepository()
		case next.State == notRepository():
			next.State = record.State{Phase: record.PhaseReady}
		}
		return next, nil
	}
	return s.apply(space, member.Entry, mark, func() error { return nil })
}

func notRepository() record.State {
	return record.State{Phase: record.PhaseFailed, Detail: failure.NotRepositoryReason}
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
	_, _, err = s.refreshRow(space, members, source)
	return err
}

func (s *reconciliation) refreshRow(
	space string,
	members []folderowner.Member,
	source folderowner.Member,
) (
	worktrees []repo.Worktree,
	listed bool,
	err error,
) {
	var refreshErr error
	if refreshable(source) {
		refreshErr = s.deps.Refresher.Refresh(space, source.Entry)
		if members, err = s.members(space); err != nil {
			return nil, false, errors.Join(refreshErr, err)
		}
	}
	worktrees, err = s.deps.Git.Worktrees(source.Owner.Root)
	if unreachable(err) {
		s.deps.Rows.Offer(space, source.Entry)
		return nil, false, refreshErr
	}
	if err != nil {
		return nil, false, errors.Join(refreshErr, fmt.Errorf("folder: worktrees %s: %w", source.Owner.Root, err))
	}
	return worktrees, true, errors.Join(refreshErr, s.settle(space, source, members, worktrees))
}

func unreachable(err error) bool {
	var denied failure.DeniedError
	return errors.As(err, &denied) || problem.IsMissing(err)
}

func (s *reconciliation) settle(
	space string,
	source folderowner.Member,
	current []folderowner.Member,
	worktrees []repo.Worktree,
) error {
	gone, err := s.gone(source, worktrees)
	if err != nil {
		s.deps.Rows.OfferListed(space, source.Entry, worktrees)
		return unlessDenied(err)
	}
	if gone {
		return s.remove(space, source)
	}
	return s.show(space, source, current, worktrees)
}

func refreshable(m folderowner.Member) bool {
	_, placed := pathOf(m)
	return placed || m.Owner.Kind == folderowner.KindPlaceholder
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
		member := folderowner.Member{Entry: folder}
		path, _ := pathOf(member)
		owner, found := folderowner.ParsePlaced(folder.Spec.Key, path)
		if found {
			member.Owner = owner
			members = append(members, member)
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
