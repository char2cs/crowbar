package provision

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	operationKind = "git.worktree-add"
	busyLabel     = "Creating worktree"

	needsApprovalReason = "needs approval"
)

func (s *Service) execute(a attempt) error {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &a.spec.Key, a.spec.ForThread)
	if err != nil {
		return fmt.Errorf("provision: start operation: %w", err)
	}
	if err = s.deps.Upserts.Upsert(a.space, a.withState(PhaseBusy, busyLabel)); err != nil {
		return s.abandon(operation, a, err)
	}
	if err = s.build(operation, a); err != nil {
		return s.abandon(operation, a, err)
	}
	if err = s.deps.Upserts.Upsert(a.space, a.withState(PhaseReady, "")); err != nil {
		return s.abandon(operation, a, err)
	}
	s.warn(operation.Succeed())
	return nil
}

func (s *Service) abandon(
	operation Operation,
	a attempt,
	cause error,
) error {
	reason, returned := failure(cause)
	s.warn(s.deps.Upserts.Upsert(a.space, a.withState(PhaseFailed, reason)))
	s.warn(operation.Fail(reason))
	return returned
}

func (s *Service) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("provision: " + err.Error())
}

func (a attempt) path() string {
	return *a.spec.Path
}

func (a attempt) withState(
	phase Phase,
	detail string,
) Spec {
	next := a.spec
	next.State = State{Phase: phase, Detail: detail}
	return next
}

func failure(cause error) (
	reason string,
	returned error,
) {
	var exists *BranchExistsError
	if errors.As(cause, &exists) {
		return exists.Error(), guest.Failed(exists.Error())
	}
	var denied guest.Error
	if errors.As(cause, &denied) && denied.Kind == guest.KindNeedsApproval {
		return needsApprovalReason, denied
	}
	return cause.Error(), guest.Failed(cause.Error())
}
