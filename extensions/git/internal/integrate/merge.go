package integrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

const (
	mergeKind        = "git.merge"
	mergeLabel       = "Merge into parent"
	mergeBusy        = "Merging"
	conflictsPending = "conflicts pending"
	squashSubject    = "Squash merge %s"

	noBranchRefusal      = "This row has no branch of its own."
	noParentRefusal      = "This branch has no parent to merge into."
	unprovisionedRefusal = "parent branch is not yet provisioned"
	parentLockedRefusal  = "parent is locked"
	nonLeafRefusal       = "rebase forbidden for non-leaf child"
)

func (s *Service) Merge(req MergeRequest) (
	result MergeResult,
	err error,
) {
	all, err := s.tree(req.Space)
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
	if strategy == lock.StrategyRebase && all.hasOwnedChild(child.Key) {
		return MergeResult{}, RefusedError{Reason: nonLeafRefusal}
	}
	return s.runMerge(req.Space, strategy, child, parent)
}

func (s *Service) runMerge(
	space string,
	strategy lock.Strategy,
	child Folder,
	parent Folder,
) (
	result MergeResult,
	err error,
) {
	j := mergeJob(child, parent)
	operation, err := s.open(space, j)
	if err != nil {
		return MergeResult{}, err
	}
	outcome, err := s.deps.Merging.Merge(mergeRequest(strategy, child, parent))
	err = s.finish(space, j, operation, noteFor(outcome), failed("merge "+child.Key, err))
	if err != nil {
		return MergeResult{}, err
	}
	return MergeResult{ConflictsPending: outcome.ConflictsPending, ParentTip: outcome.ParentTip}, nil
}

func mergePair(
	all tree,
	key string,
) (
	child Folder,
	parent Folder,
	err error,
) {
	child, found := all.find(key)
	if !found || child.Kind != KindWorktree {
		return Folder{}, Folder{}, RefusedError{Reason: noBranchRefusal}
	}
	parent, found = all.ownedParent(child)
	if !found {
		return Folder{}, Folder{}, RefusedError{Reason: noParentRefusal}
	}
	if err = refuseParent(parent); err != nil {
		return Folder{}, Folder{}, err
	}
	if child.Busy || parent.Busy {
		return Folder{}, Folder{}, BusyError{Key: busyKey(child, parent)}
	}
	return child, parent, nil
}

func refuseParent(parent Folder) error {
	if parent.Kind == KindPlaceholder {
		return RefusedError{Reason: unprovisionedRefusal}
	}
	if parent.Locked {
		return RefusedError{Reason: parentLockedRefusal}
	}
	return nil
}

func busyKey(
	child Folder,
	parent Folder,
) string {
	if child.Busy {
		return child.Key
	}
	return parent.Key
}

func (s *Service) strategyOf(
	req MergeRequest,
	child Folder,
) (
	strategy lock.Strategy,
	err error,
) {
	if req.Strategy != "" {
		return req.Strategy, nil
	}
	strategy, err = s.deps.Strategies.Strategy(child.Key)
	if err != nil {
		return "", fmt.Errorf("integrate: merge strategy: %w", err)
	}
	return strategy, nil
}

func mergeJob(
	child Folder,
	parent Folder,
) job {
	return job{kind: mergeKind, label: mergeLabel, busy: mergeBusy, keys: []string{child.Key, parent.Key}}
}

func mergeRequest(
	strategy lock.Strategy,
	child Folder,
	parent Folder,
) merge.Request {
	return merge.Request{
		Strategy:     merge.Strategy(strategy),
		ParentPath:   parent.Path,
		ParentBranch: parent.Branch,
		ChildPath:    child.Path,
		ChildBranch:  child.Branch,
		Subject:      fmt.Sprintf(squashSubject, child.Branch),
	}
}

func noteFor(outcome merge.Outcome) string {
	if outcome.ConflictsPending {
		return conflictsPending
	}
	return ""
}
