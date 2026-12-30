package perform

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	operationKind = "git.worktree-add"
	busyLabel     = "Creating worktree"

	needsApprovalReason = "needs approval"
)

func (s *performer) Execute(attempt trial.Attempt) error {
	operation, err := s.operations.Start(operationKind, busyLabel, &attempt.Spec.Key, attempt.Spec.ForThread)
	if err != nil {
		return fmt.Errorf("provision: start operation: %w", err)
	}
	if err = s.upserts.Upsert(attempt.Space, attempt.WithState(spec.PhaseBusy, busyLabel)); err != nil {
		return s.abandon(operation, attempt, err)
	}
	if err = s.builder.Build(operation, attempt); err != nil {
		return s.abandon(operation, attempt, err)
	}
	if err = s.upserts.Upsert(attempt.Space, attempt.WithState(spec.PhaseReady, "")); err != nil {
		return s.abandon(operation, attempt, err)
	}
	s.warn(operation.Succeed())
	return nil
}

func (s *performer) abandon(
	operation port.Operation,
	attempt trial.Attempt,
	cause error,
) error {
	reason, returned := failure(cause)
	s.warn(cause)
	s.warn(s.upserts.Upsert(attempt.Space, attempt.WithState(spec.PhaseFailed, reason)))
	s.warn(operation.Fail(reason))
	return returned
}

func (s *performer) warn(err error) {
	if err == nil {
		return
	}
	s.logger.Warn("provision: " + err.Error())
}

func failure(cause error) (
	reason string,
	returned error,
) {
	var exists *trial.BranchExistsError
	if errors.As(cause, &exists) {
		return exists.Error(), problem.Failed(exists.Error())
	}
	var taken *fault.BranchExistsError
	if errors.As(cause, &taken) {
		reason = (&trial.BranchExistsError{Branch: taken.Branch}).Error()
		return reason, problem.Failed(reason)
	}
	var denied problem.Error
	if errors.As(cause, &denied) && denied.Kind == problem.KindNeedsApproval {
		return needsApprovalReason, denied
	}
	return wording.Readable(cause), problem.Failed(wording.Readable(cause))
}

type performer struct {
	operations port.Operations
	upserts    spec.Upserts
	logger     port.Logger
	builder    craft.Builder
}

func New(
	operations port.Operations,
	upserts spec.Upserts,
	logger port.Logger,
	builder craft.Builder,
) Executor {
	return &performer{operations: operations, upserts: upserts, logger: logger, builder: builder}
}
