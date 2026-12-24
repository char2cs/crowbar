package combine

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type combiner struct {
	session run.Session
}

const (
	MergeKind     = "git.merge"
	mergeLabel    = "Merge into parent"
	mergeBusy     = "Merging"
	squashSubject = "Squash merge %s"

	noParentRefusal      = "This branch has no parent to merge into."
	unprovisionedRefusal = "parent branch is not yet provisioned"
	parentLockedRefusal  = "parent is locked"
	nonLeafRefusal       = "rebase forbidden for non-leaf child"
	headRevision         = "HEAD"
	detachedRefusal      = "The parent checkout is not on a branch."
)

func (s *combiner) Merge(req MergeRequest) (
	result MergeResult,
	err error,
) {
	all, err := s.session.Tree(req.Space)
	if err != nil {
		return MergeResult{}, err
	}
	child, parent, err := mergePair(all, req.Key)
	if err != nil {
		return MergeResult{}, err
	}
	strategy, err := s.strategyOf(req, child)
	if err != nil {
		return MergeResult{}, err
	}
	if strategy == scope.StrategyRebase && all.HasOwnedChild(child.Key) {
		return MergeResult{}, refuse.Error{Reason: nonLeafRefusal}
	}
	return s.runMerge(req.Space, strategy, child, parent)
}

func (s *combiner) runMerge(
	space string,
	strategy scope.Strategy,
	child kind.Folder,
	parent kind.Folder,
) (
	result MergeResult,
	err error,
) {
	forks := status.New(s.session.Deps().Git)
	tip, err := forks.RevParse(child.Path, headRevision)
	if err != nil {
		return MergeResult{}, fmt.Errorf("integrate: tip of %s: %w", child.Key, err)
	}
	j := mergeJob(child, parent)
	operation, err := s.session.Open(space, j)
	if err != nil {
		return MergeResult{}, err
	}
	outcome, err := s.session.Deps().Merging.Merge(mergeRequest(strategy, child, parent))
	if err == nil {
		err = s.markSquashed(strategy, child, parent, status.Landing{Tip: tip, Parent: outcome.ParentTip}, outcome)
	}
	err = s.session.Finish(space, j, operation, lifecycle.NoteFor(outcome), lifecycle.Failed("merge "+child.Key, err))
	if err != nil {
		return MergeResult{}, err
	}
	return MergeResult{ConflictsPending: outcome.ConflictsPending, ParentTip: outcome.ParentTip}, nil
}

func (s *combiner) markSquashed(
	strategy scope.Strategy,
	child kind.Folder,
	parent kind.Folder,
	landing status.Landing,
	outcome plan.Outcome,
) error {
	squashed := strategy == scope.StrategySquash
	if !squashed || outcome.ConflictsPending {
		return nil
	}
	if err := status.New(s.session.Deps().Git).MarkMerged(child.Path, parent.Branch, landing); err != nil {
		return fmt.Errorf("integrate: fork point of %s: %w", child.Key, err)
	}
	return nil
}

func mergePair(
	all lifecycle.Tree,
	key string,
) (
	child kind.Folder,
	parent kind.Folder,
	err error,
) {
	child, found := all.Find(key)
	if !found || child.Kind != kind.Worktree {
		return kind.Folder{}, kind.Folder{}, refuse.Error{Reason: refuse.NoBranchRefusal}
	}
	parent, found = all.OwnedParent(child)
	if !found {
		return kind.Folder{}, kind.Folder{}, refuse.Error{Reason: noParentRefusal}
	}
	if err = refuseParent(parent); err != nil {
		return kind.Folder{}, kind.Folder{}, err
	}
	if child.Busy || parent.Busy {
		return kind.Folder{}, kind.Folder{}, refuse.BusyError{Key: busyKey(child, parent)}
	}
	return child, parent, nil
}

func refuseParent(parent kind.Folder) error {
	if parent.Kind == kind.Placeholder {
		return refuse.Error{Reason: unprovisionedRefusal}
	}
	if parent.Locked {
		return refuse.Error{Reason: parentLockedRefusal}
	}
	if parent.Branch == "" {
		return refuse.Error{Reason: detachedRefusal}
	}
	return nil
}

func busyKey(
	child kind.Folder,
	parent kind.Folder,
) string {
	if child.Busy {
		return child.Key
	}
	return parent.Key
}

func (s *combiner) strategyOf(
	req MergeRequest,
	child kind.Folder,
) (
	strategy scope.Strategy,
	err error,
) {
	if req.Strategy != "" {
		return req.Strategy, nil
	}
	strategy, err = s.session.Deps().Strategies.Strategy(child.Key)
	if err != nil {
		return "", fmt.Errorf("integrate: merge strategy: %w", err)
	}
	return strategy, nil
}

func mergeJob(
	child kind.Folder,
	parent kind.Folder,
) lifecycle.Job {
	return lifecycle.Job{Kind: MergeKind, Label: mergeLabel, Busy: mergeBusy, Keys: []string{child.Key, parent.Key}}
}

func mergeRequest(
	strategy scope.Strategy,
	child kind.Folder,
	parent kind.Folder,
) plan.Request {
	return plan.Request{
		Strategy:     plan.Strategy(strategy),
		ParentPath:   parent.Path,
		ParentBranch: parent.Branch,
		ChildPath:    child.Path,
		ChildBranch:  child.Branch,
		Subject:      fmt.Sprintf(squashSubject, child.Branch),
	}
}

func (s *combiner) MergeAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := input.DecodeValues[input.StrategyValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	merged, err := s.Merge(MergeRequest{
		Space:    call.SpaceID,
		Key:      input.OwnedKey(call),
		Strategy: values.Strategy,
	})
	if err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	encoded, err := input.EncodeValue(mergeReply{ConflictsPending: merged.ConflictsPending})
	if err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{Value: encoded}, nil
}

func New(session run.Session) Merger {
	return &combiner{session: session}
}
