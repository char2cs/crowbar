package perform

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

const (
	operationKind = "git.worktree-add"
	busyLabel     = "Creating worktree"

	needsApprovalReason = "needs approval"
)

func (s *executor) Execute(a trial.Attempt) error {
	operation, err := s.session.Deps.Operations.Start(operationKind, busyLabel, &a.Spec.Key, a.Spec.ForThread)
	if err != nil {
		return fmt.Errorf("provision: start operation: %w", err)
	}
	if err = s.session.Deps.Upserts.Upsert(a.Space, a.WithState(spec.PhaseBusy, busyLabel)); err != nil {
		return s.abandon(operation, a, err)
	}
	if err = s.builder.Build(operation, a); err != nil {
		return s.abandon(operation, a, err)
	}
	if err = s.session.Deps.Upserts.Upsert(a.Space, a.WithState(spec.PhaseReady, "")); err != nil {
		return s.abandon(operation, a, err)
	}
	s.warn(operation.Succeed())
	return nil
}

func (s *executor) abandon(
	operation port.Operation,
	a trial.Attempt,
	cause error,
) error {
	reason, returned := failure(cause)
	s.warn(s.session.Deps.Upserts.Upsert(a.Space, a.WithState(spec.PhaseFailed, reason)))
	s.warn(operation.Fail(reason))
	return returned
}

func (s *executor) warn(err error) {
	if err == nil {
		return
	}
	s.session.Deps.Logger.Warn("provision: " + err.Error())
}

func failure(cause error) (
	reason string,
	returned error,
) {
	var exists *trial.BranchExistsError
	if errors.As(cause, &exists) {
		return exists.Error(), problem.Failed(exists.Error())
	}
	var denied problem.Error
	if errors.As(cause, &denied) && denied.Kind == problem.KindNeedsApproval {
		return needsApprovalReason, denied
	}
	return cause.Error(), problem.Failed(cause.Error())
}

type executor struct {
	session *setup.Session
	builder craft.Builder
}

func New(
	session *setup.Session,
	builder craft.Builder,
) Executor {
	return &executor{session: session, builder: builder}
}
