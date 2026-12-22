package branchimport

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	reasonNotHeld   = "this row has no held branch"
	reasonNoFolder  = "no folder %s"
	reasonAddFailed = "worktree add: %v"
)

func (s *Service) Detach(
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
	branch := plan.BranchOf(held, stored.Spec)
	if err = s.release(call, held.Root, branch); err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{}, s.rehome(call, held.Root, branch, stored)
}

func (s *Service) release(
	call invocation.Call,
	repo string,
	branch string,
) error {
	holder, err := s.deps.Holders.ResolveHolder(repo, branch)
	if err != nil {
		return fmt.Errorf("branchimport: resolve holder of %s: %w", branch, err)
	}
	if holder.Kind == checkout.Free {
		return nil
	}
	switch holder.Repair(owner.Inside(call.SpaceRoot, holder.Path)) {
	case checkout.RepairRetry:
		return problem.Failed(checkout.ReasonHeldManaged)
	case checkout.RepairNone:
		return problem.Failed(checkout.ReasonHeldOutside)
	case checkout.RepairDetach:
	}
	if err = s.deps.Detacher.Detach(holder.Path); err != nil {
		return fmt.Errorf("branchimport: detach %s: %w", holder.Path, err)
	}
	return nil
}

func (s *Service) rehome(
	call invocation.Call,
	repo string,
	branch string,
	stored store.Entry,
) error {
	operation, err := s.deps.Operations.Start(operationKind, busyLabel, &call.FolderKey, nil)
	if err != nil {
		return fmt.Errorf("branchimport: start operation: %w", err)
	}
	if err = s.readd(call, repo, branch, stored); err != nil {
		s.warn(operation.Fail(err.Error()))
		return err
	}
	s.warn(operation.Succeed())
	return nil
}

func (s *Service) readd(
	call invocation.Call,
	repo string,
	branch string,
	stored store.Entry,
) error {
	path, err := s.allocate(call.SpaceID, branch)
	if err != nil {
		return err
	}
	if _, err = s.deps.Checkouts.AddExisting(repo, path, branch); err != nil {
		return problem.Failed(fmt.Sprintf(reasonAddFailed, err))
	}
	spec := stored.Spec
	spec.Path = &path
	spec.State = record.State{Phase: record.PhaseReady}
	ready, err := s.upsert(call.SpaceID, spec, stored.Rev)
	if err != nil {
		return err
	}
	s.warn(s.offer(ready.ID, nil))
	return nil
}

func (s *Service) abandon(
	operation work.Operation,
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
	if upsertErr == nil {
		s.warn(s.offer(failed.ID, found.Actions))
	}
	s.warn(operation.Fail(found.Reason))
	return failed, found.Err
}

func (s *Service) failureOf(
	a plan.Attempt,
	cause error,
) plan.Failure {
	var denied problem.Error
	if errors.As(cause, &denied) && denied.Kind == problem.KindNeedsApproval {
		return plan.Failure{Reason: plan.NeedsApprovalReason, Actions: []string{plan.RetryAction}, Err: denied}
	}
	if held, found := s.heldFailure(a); found {
		return held
	}
	reason := plan.ReasonOf(cause, a.Branch)
	return plan.Failure{Reason: reason, Actions: []string{plan.RetryAction}, Err: problem.Failed(reason)}
}

func (s *Service) heldFailure(a plan.Attempt) (
	held plan.Failure,
	found bool,
) {
	holder, err := s.deps.Holders.ResolveHolder(a.Repo, a.Branch)
	if err != nil {
		s.warn(err)
		return plan.Failure{}, false
	}
	if holder.Kind == checkout.Free {
		return plan.Failure{}, false
	}
	switch holder.Repair(owner.Inside(a.SpaceRoot, holder.Path)) {
	case checkout.RepairRetry:
		return plan.Refusal(checkout.ReasonHeldManaged, plan.RetryAction), true
	case checkout.RepairNone:
		return plan.Refusal(checkout.ReasonHeldOutside), true
	case checkout.RepairDetach:
	}
	return plan.Refusal(fmt.Sprintf(checkout.ReasonHeldAt, a.Branch, holder.Path), plan.DetachAction), true
}

func (s *Service) offer(
	folderID string,
	actions []string,
) error {
	kept := slices.DeleteFunc(slices.Clone(s.deps.Actions.Get(folderID)), plan.IsRepair)
	for _, id := range actions {
		kept = append(kept, action.State{ID: id, Enabled: true})
	}
	if err := s.deps.Actions.Set(folderID, kept); err != nil {
		return fmt.Errorf("branchimport: offer %s: %w", folderID, err)
	}
	return nil
}
