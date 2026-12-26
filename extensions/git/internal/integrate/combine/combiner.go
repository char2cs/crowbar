package combine

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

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
	mergeStranded = "The branch was merged, but its row could not be updated"
	squashSubject = "Squash merge %s"
	detachedExit  = 1

	noParentRefusal      = "This branch has no parent to merge into."
	unprovisionedRefusal = "parent branch is not yet provisioned"
	parentLockedRefusal  = "parent is locked"
	detachedRefusal      = "The parent is not on a branch. Check one out there, then merge again."
	nonLeafRefusal       = "rebase forbidden for non-leaf child"
	conflictedRefusal    = "%s could not be %s %s: conflicts in %s. %s"
	nothingChanged       = "Nothing was changed."
	leftConflicted       = "Undoing it failed, so %s is left with the conflicts."
	mergedInto           = "merged into"
	rebasedOnto          = "rebased onto"
	headRevision         = "HEAD"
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
	if parent, err = s.attached(parent); err != nil {
		return MergeResult{}, err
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
	forks := status.New(s.session.Deps().Git, s.session.Deps().Logger)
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
	result = MergeResult{ConflictsPending: outcome.ConflictsPending, ParentTip: outcome.ParentTip}
	if outcome.ConflictsPending {
		result.Refusal, err = s.conflictRefusal(strategy, child, parent, outcome)
	}
	return result, err
}

func (s *combiner) conflictRefusal(
	strategy scope.Strategy,
	child kind.Folder,
	parent kind.Folder,
	outcome plan.Outcome,
) (
	refusal string,
	err error,
) {
	rebasing := strategy == scope.StrategyRebase
	verb, left := mergedInto, parent.Branch
	if rebasing {
		verb, left = rebasedOnto, child.Branch
	}
	if outcome.Stuck {
		return refusalText(child, parent, verb, outcome.ConflictFiles, fmt.Sprintf(leftConflicted, left)), nil
	}
	forks := status.New(s.session.Deps().Git, s.session.Deps().Logger)
	ask := forks.Conflicts
	if rebasing {
		ask = forks.RebaseConflicts
	}
	standing, err := ask(child.Path, parent.Branch)
	if err != nil {
		return "", fmt.Errorf("integrate: conflicts of %s: %w", child.Key, err)
	}
	if standing {
		return "", nil
	}
	return refusalText(child, parent, verb, outcome.ConflictFiles, nothingChanged), nil
}

func refusalText(
	child kind.Folder,
	parent kind.Folder,
	verb string,
	files int,
	after string,
) string {
	noun := "files"
	if files == 1 {
		noun = "file"
	}
	counted := fmt.Sprintf("%d %s", files, noun)
	return fmt.Sprintf(conflictedRefusal, child.Branch, verb, parent.Branch, counted, after)
}

func (s *combiner) markSquashed(
	strategy scope.Strategy,
	child kind.Folder,
	parent kind.Folder,
	landing status.Landing,
	outcome plan.Outcome,
) error {
	squashed := strategy == scope.StrategySquash
	landed := outcome.ParentTip != "" && !outcome.ConflictsPending
	if !squashed || !landed {
		return nil
	}
	if err := status.New(s.session.Deps().Git, s.session.Deps().Logger).MarkMerged(child.Path, parent.Branch, landing); err != nil {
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

func (s *combiner) attached(parent kind.Folder) (
	on kind.Folder,
	err error,
) {
	result, err := s.session.Deps().Git.Run(parent.Path, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return kind.Folder{}, fmt.Errorf("integrate: parent branch: %w", err)
	}
	if result.ExitCode == detachedExit {
		return kind.Folder{}, refuse.Error{Reason: detachedRefusal}
	}
	if err = cli.RequireSuccess("symbolic-ref", result); err != nil {
		return kind.Folder{}, fmt.Errorf("integrate: parent branch: %w", err)
	}
	parent.Branch = strings.TrimSpace(result.Stdout)
	return parent, nil
}

func mergeJob(
	child kind.Folder,
	parent kind.Folder,
) lifecycle.Job {
	return lifecycle.Job{
		Kind:     MergeKind,
		Label:    mergeLabel,
		Busy:     mergeBusy,
		Stranded: mergeStranded,
		Keys:     []string{child.Key, parent.Key},
	}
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
	if merged.Refusal != "" {
		return answer.ActionResult{}, refuse.ActionError(refuse.Error{Reason: merged.Refusal})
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
