package branchimport

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	reasonNotHeld   = "this row has no held branch"
	reasonNoFolder  = "no folder %s"
	reasonAddFailed = "worktree add: %v"
)

func (s *importer) Detach(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	held, owned := owner.ParseKey(call.FolderKey)
	if !owned || held.Kind == owner.KindRepo {
		return answer.ActionResult{}, problem.Invalid(reasonNotHeld)
	}
	known, err := s.rosterOf(call.SpaceID, held.Root)
	if err != nil {
		return answer.ActionResult{}, err
	}
	stored, found := known.ByKey[call.FolderKey]
	if !found {
		return answer.ActionResult{}, problem.Error{Kind: problem.KindNotFound, Message: fmt.Sprintf(reasonNoFolder, call.FolderKey)}
	}
	held, _ = owner.ParsePlaced(call.FolderKey, record.PathText(stored.Spec.Path))
	branch := plan.BranchOf(held, stored.Spec)
	if err = s.release(call, held.Root, branch); err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{}, s.rehome(call, held.Root, branch, stored)
}

func (s *importer) release(
	call invocation.Call,
	repo string,
	branch string,
) error {
	holder, err := s.deps.Holders.ResolveHolder(repo, branch)
	if err != nil {
		return fmt.Errorf("branchimport: resolve holder of %s: %w", branch, err)
	}
	switch {
	case holder.Kind == checkout.Free:
		return nil
	case holder.Retryable():
		return problem.Failed(checkout.ReasonHeldManaged)
	case !holder.Detachable(call.SpaceRoot):
		return problem.Failed(holder.OutsideReason())
	}
	if err = s.deps.Detacher.Detach(holder.Path); err != nil {
		return fmt.Errorf("branchimport: detach %s: %w", holder.Path, err)
	}
	return nil
}

func (s *importer) rehome(
	call invocation.Call,
	repo string,
	branch string,
	stored store.Entry,
) error {
	started, err := s.deps.Operations.Start(operationKind, busyLabel, &call.FolderKey, nil)
	if err != nil {
		return fmt.Errorf("branchimport: start operation: %w", err)
	}
	if err = s.readd(call, repo, branch, stored); err != nil {
		s.warn(err)
		s.warn(started.Fail(wording.Readable(err)))
		return err
	}
	s.warn(started.Succeed())
	return nil
}

func (s *importer) readd(
	call invocation.Call,
	repo string,
	branch string,
	stored store.Entry,
) error {
	path, err := s.pathOf(call.SpaceID, branch, stored)
	if err != nil {
		return err
	}
	if _, err = s.deps.Checkouts.AddExisting(repo, path, branch); err != nil {
		return problem.Failed(fmt.Sprintf(reasonAddFailed, err))
	}
	spec := stored.Spec
	spec.Path = &path
	spec.State = record.State{Phase: record.PhaseReady}
	if _, err = s.upsert(call.SpaceID, spec, stored.Rev); err != nil {
		return err
	}
	return nil
}

func (s *importer) pathOf(
	space string,
	branch string,
	stored store.Entry,
) (
	path string,
	err error,
) {
	if stored.Spec.Path != nil && *stored.Spec.Path != "" {
		return *stored.Spec.Path, nil
	}
	return s.allocate(space, branch)
}

func (s *importer) abandon(
	started operation.Operation,
	a plan.Attempt,
	stored store.Entry,
	cause error,
) (
	failed store.Entry,
	err error,
) {
	found := s.failureOf(a, cause)
	state := record.State{Phase: record.PhaseFailed, Detail: found.Reason}
	failed, upsertErr := s.upsert(a.Space, a.Spec(state), stored.Rev)
	if upsertErr != nil {
		s.warn(upsertErr)
		failed = stored
	}
	s.warn(started.Fail(found.Reason))
	return failed, found.Err
}

func (s *importer) failureOf(
	a plan.Attempt,
	cause error,
) plan.Failure {
	var denied problem.Error
	if errors.As(cause, &denied) && denied.Kind == problem.KindNeedsApproval {
		return plan.Failure{Reason: plan.NeedsApprovalReason, Err: denied}
	}
	if held, found := s.heldFailure(a); found {
		return held
	}
	reason := plan.ReasonOf(cause, a.Branch)
	return plan.Failure{Reason: reason, Err: problem.Failed(reason)}
}

func (s *importer) heldFailure(a plan.Attempt) (
	held plan.Failure,
	found bool,
) {
	holder, err := s.deps.Holders.ResolveHolder(a.Repo, a.Branch)
	if err != nil {
		s.warn(err)
		return plan.Failure{}, false
	}
	switch {
	case holder.Kind == checkout.Free:
		return plan.Failure{}, false
	case holder.Retryable():
		return plan.Refusal(checkout.ReasonHeldManaged), true
	case !holder.Detachable(a.SpaceRoot):
		return plan.Refusal(holder.OutsideReason()), true
	}
	return plan.Refusal(fmt.Sprintf(checkout.ReasonHeldAt, a.Branch, holder.Path)), true
}
