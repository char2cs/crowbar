package branchimport

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	needsApprovalReason = "needs approval"
	reasonHeldOutside   = "held outside this Space"
	reasonHeldManaged   = "branch is checked out in another Crowbar workspace"
	reasonHeldAt        = "branch %s is checked out at %s"
	reasonExists        = "branch %s already exists"
	retryAction         = "git.retry"
	detachAction        = "git.detach"
)

type failure struct {
	reason  string
	actions []string
	err     error
}

func (s *Service) abandon(
	operation Operation,
	a attempt,
	stored store.Stored,
	cause error,
) (
	failed store.Stored,
	err error,
) {
	found := s.failureOf(a, cause)
	state := record.State{Phase: record.PhaseFailed, Detail: found.reason}
	failed, upsertErr := s.upsert(a.space, a.spec(state), stored.Rev)
	if upsertErr != nil {
		s.warn(upsertErr)
		failed = stored
	}
	if upsertErr == nil {
		s.warn(s.offer(failed.ID, found.actions))
	}
	s.warn(operation.Fail(found.reason))
	return failed, found.err
}

func (s *Service) failureOf(
	a attempt,
	cause error,
) failure {
	var denied guest.Error
	if errors.As(cause, &denied) && denied.Kind == guest.KindNeedsApproval {
		return failure{reason: needsApprovalReason, actions: []string{retryAction}, err: denied}
	}
	if held, found := s.heldFailure(a); found {
		return held
	}
	reason := reasonOf(cause, a.branch)
	return failure{reason: reason, actions: []string{retryAction}, err: guest.Failed(reason)}
}

func (s *Service) heldFailure(a attempt) (
	held failure,
	found bool,
) {
	holder, err := s.deps.Holders.ResolveHolder(a.repo, a.branch)
	if err != nil {
		s.warn(err)
		return failure{}, false
	}
	switch {
	case holder.Kind == worktree.Free:
		return failure{}, false
	case holder.Kind == worktree.HeldByManaged:
		return refusal(reasonHeldManaged, retryAction), true
	case !owner.Inside(a.spaceRoot, holder.Path):
		return refusal(reasonHeldOutside), true
	}
	return refusal(fmt.Sprintf(reasonHeldAt, a.branch, holder.Path), detachAction), true
}

func refusal(
	reason string,
	actions ...string,
) failure {
	return failure{reason: reason, actions: actions, err: guest.Failed(reason)}
}

func reasonOf(
	cause error,
	branch string,
) string {
	var exists *worktree.BranchExistsError
	if errors.As(cause, &exists) {
		return fmt.Sprintf(reasonExists, branch)
	}
	return cause.Error()
}

func (s *Service) offer(
	folderID string,
	actions []string,
) error {
	kept := slices.DeleteFunc(slices.Clone(s.deps.Actions.Get(folderID)), isRepair)
	for _, action := range actions {
		kept = append(kept, lock.ActionState{ID: action, Enabled: true})
	}
	if err := s.deps.Actions.Set(folderID, kept); err != nil {
		return fmt.Errorf("branchimport: offer %s: %w", folderID, err)
	}
	return nil
}

func isRepair(state lock.ActionState) bool {
	return state.ID == retryAction || state.ID == detachAction
}
