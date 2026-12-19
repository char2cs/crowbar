package combine

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

const (
	MergeKind        = "git.merge"
	mergeLabel       = "Merge into parent"
	mergeBusy        = "Merging"
	conflictsPending = "conflicts pending"
	squashSubject    = "Squash merge %s"

	NoBranchRefusal      = "This row has no branch of its own."
	noParentRefusal      = "This branch has no parent to merge into."
	unprovisionedRefusal = "parent branch is not yet provisioned"
	parentLockedRefusal  = "parent is locked"
	nonLeafRefusal       = "rebase forbidden for non-leaf child"
)

func (s *Merger) Merge(req MergeRequest) (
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
		return MergeResult{}, refuse.RefusedError{Reason: nonLeafRefusal}
	}
	return s.runMerge(req.Space, strategy, child, parent)
}

func (s *Merger) runMerge(
	space string,
	strategy scope.Strategy,
	child kind.Folder,
	parent kind.Folder,
) (
	result MergeResult,
	err error,
) {
	j := mergeJob(child, parent)
	operation, err := s.session.Open(space, j)
	if err != nil {
		return MergeResult{}, err
	}
	outcome, err := s.session.Deps().Merging.Merge(mergeRequest(strategy, child, parent))
	err = s.session.Finish(space, j, operation, NoteFor(outcome), lifecycle.Failed("merge "+child.Key, err))
	if err != nil {
		return MergeResult{}, err
	}
	return MergeResult{ConflictsPending: outcome.ConflictsPending, ParentTip: outcome.ParentTip}, nil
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
		return kind.Folder{}, kind.Folder{}, refuse.RefusedError{Reason: NoBranchRefusal}
	}
	parent, found = all.OwnedParent(child)
	if !found {
		return kind.Folder{}, kind.Folder{}, refuse.RefusedError{Reason: noParentRefusal}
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
		return refuse.RefusedError{Reason: unprovisionedRefusal}
	}
	if parent.Locked {
		return refuse.RefusedError{Reason: parentLockedRefusal}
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

func (s *Merger) strategyOf(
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

func NoteFor(outcome plan.Outcome) string {
	if outcome.ConflictsPending {
		return conflictsPending
	}
	return ""
}
