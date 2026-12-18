package branchimport

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	operationKind = "git.worktree-add"
	busyLabel     = "Creating worktree"
)

func (t target) attempt(
	branch string,
	path string,
	parent string,
	thread *string,
) attempt {
	key := owner.WorktreeKey(t.repo, path)
	return attempt{
		space:     t.call.SpaceID,
		spaceRoot: t.call.SpaceRoot,
		repo:      t.repo,
		branch:    branch,
		path:      path,
		key:       key,
		parent:    parent,
		thread:    thread,
		rev:       t.roster.byKey[key].Rev,
	}
}

func (a attempt) spec(state record.State) record.Spec {
	path := a.path
	parent := a.parent
	return record.Spec{
		Key:       a.key,
		Parent:    &parent,
		Path:      &path,
		Style:     record.Style{Font: record.FontText, Label: a.branch, TitleFrom: record.TitleFromThread},
		State:     state,
		ForThread: a.thread,
	}
}

func (s *Service) provisionBranch(a attempt) (
	stored store.Stored,
	err error,
) {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &a.key, a.thread)
	if err != nil {
		return store.Stored{}, fmt.Errorf("branchimport: start operation: %w", err)
	}
	busy, err := s.upsert(a.space, a.spec(record.State{Phase: record.PhaseBusy, Detail: busyLabel}), a.rev)
	if err != nil {
		return s.abandon(operation, a, store.Stored{Rev: a.rev}, err)
	}
	if err = s.save(operation, a); err != nil {
		return s.abandon(operation, a, busy, err)
	}
	if _, err = s.deps.Checkouts.Create(a.repo, a.path, a.branch, worktree.Parent{}); err != nil {
		return s.abandon(operation, a, busy, err)
	}
	return s.settled(operation, a, busy)
}

func (s *Service) settled(
	operation Operation,
	a attempt,
	busy store.Stored,
) (
	stored store.Stored,
	err error,
) {
	stored, err = s.upsert(a.space, a.spec(record.State{Phase: record.PhaseReady}), busy.Rev)
	if err != nil {
		return s.abandon(operation, a, busy, err)
	}
	s.warn(operation.Succeed())
	retriedRow := a.rev != 0
	if retriedRow {
		s.warn(s.offer(stored.ID, nil))
	}
	return stored, nil
}

func (s *Service) save(
	operation Operation,
	a attempt,
) error {
	sha, err := s.deps.Tips.LocalTip(a.repo, a.branch)
	if err != nil {
		return fmt.Errorf("branchimport: resolve tip of %s: %w", a.branch, err)
	}
	encoded, err := guest.EncodeJSON(provision.RetryState{Kind: provision.RetryKind, Branch: a.branch, Sha: sha})
	if err != nil {
		return fmt.Errorf("branchimport: encode retry state: %w", err)
	}
	operation.SaveState(string(encoded))
	return nil
}

func (s *Service) mint(
	space string,
	stored store.Stored,
) error {
	id, err := s.deps.Threads.Create(space, stored.Spec.Key)
	if err != nil {
		return fmt.Errorf("branchimport: thread for %s: %w", stored.Spec.Key, err)
	}
	spec := stored.Spec
	spec.ForThread = &id
	_, err = s.upsert(space, spec, stored.Rev)
	return err
}

func (s *Service) upsert(
	space string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Stored,
	err error,
) {
	stored, err = s.deps.Upserts.Upsert(space, spec, rev)
	if err != nil {
		return store.Stored{}, fmt.Errorf("branchimport: upsert %s: %w", spec.Key, err)
	}
	return stored, nil
}
