package branchimport

import (
	"fmt"

	trial "github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

const (
	operationKind = "git.worktree-add"
	busyLabel     = "Creating worktree"
)

func (s *Service) provisionBranch(a plan.Attempt) (
	stored store.Entry,
	err error,
) {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &a.Key, a.Thread)
	if err != nil {
		return store.Entry{}, fmt.Errorf("branchimport: start operation: %w", err)
	}
	busy, err := s.upsert(a.Space, a.Spec(record.State{Phase: record.PhaseBusy, Detail: busyLabel}), a.Rev)
	if err != nil {
		return s.abandon(operation, a, store.Entry{Rev: a.Rev}, err)
	}
	if err = s.save(operation, a); err != nil {
		return s.abandon(operation, a, busy, err)
	}
	if _, err = s.deps.Checkouts.Create(a.Repo, a.Path, a.Branch, checkout.Parent{}); err != nil {
		return s.abandon(operation, a, busy, err)
	}
	return s.settled(operation, a, busy)
}

func (s *Service) settled(
	operation work.Operation,
	a plan.Attempt,
	busy store.Entry,
) (
	stored store.Entry,
	err error,
) {
	stored, err = s.upsert(a.Space, a.Spec(record.State{Phase: record.PhaseReady}), busy.Rev)
	if err != nil {
		return s.abandon(operation, a, busy, err)
	}
	s.warn(operation.Succeed())
	retriedRow := a.Rev != 0
	if retriedRow {
		s.warn(s.offer(stored.ID, nil))
	}
	return stored, nil
}

func (s *Service) save(
	operation work.Operation,
	a plan.Attempt,
) error {
	sha, err := s.deps.Tips.LocalTip(a.Repo, a.Branch)
	if err != nil {
		return fmt.Errorf("branchimport: resolve tip of %s: %w", a.Branch, err)
	}
	encoded, err := codec.EncodeJSON(trial.RetryState{Kind: trial.RetryKind, Branch: a.Branch, Sha: sha})
	if err != nil {
		return fmt.Errorf("branchimport: encode retry state: %w", err)
	}
	operation.SaveState(string(encoded))
	return nil
}

func (s *Service) mint(
	space string,
	stored store.Entry,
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
	stored store.Entry,
	err error,
) {
	stored, err = s.deps.Upserts.Upsert(space, spec, rev)
	if err != nil {
		return store.Entry{}, fmt.Errorf("branchimport: upsert %s: %w", spec.Key, err)
	}
	return stored, nil
}
