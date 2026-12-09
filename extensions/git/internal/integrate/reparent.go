package integrate

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

const (
	reparentKind  = "git.reparent"
	reparentLabel = "Move branch"
	reparentBusy  = "Moving"

	notCheckedOutRefusal = "That branch hasn't been checked out yet — try again once it has"
	crossContextRefusal  = "A row stays in the project home or the repo it belongs to"
	selfParentRefusal    = "cannot reparent a workspace onto itself"
	childrenRefusal      = "child has children"
	workingRefusal       = "workspace has a working chat"
	lockedRefusal        = "workspace is locked"
	notMovableRefusal    = "This row cannot be moved."
)

func (s *Service) Reparent(req ReparentRequest) (
	result ReparentResult,
	err error,
) {
	all, err := s.tree(req.Space)
	if err != nil {
		return ReparentResult{}, err
	}
	child, found := all.find(req.Key)
	if !found || child.Kind != KindWorktree {
		return ReparentResult{}, RefusedError{Reason: notMovableRefusal}
	}
	target, found := all.find(req.ToOwnedKey)
	if !found {
		return ReparentResult{}, RefusedError{Reason: crossContextRefusal}
	}
	current, hasCurrent := all.ownedParent(child)
	if hasCurrent && current.Key == target.Key {
		return ReparentResult{}, nil
	}
	if err = s.refuseMove(all, child, target); err != nil {
		return ReparentResult{}, err
	}
	return s.runReparent(req.Space, child, target, current)
}

func (s *Service) runReparent(
	space string,
	child Folder,
	target Folder,
	current Folder,
) (
	result ReparentResult,
	err error,
) {
	j := reparentJob(child)
	operation, err := s.open(space, j)
	if err != nil {
		return ReparentResult{}, err
	}
	outcome, err := s.replay(space, child, target, current)
	err = s.finish(space, j, operation, noteFor(outcome), err)
	if err != nil {
		return ReparentResult{}, err
	}
	return ReparentResult{Moved: true, ConflictsPending: outcome.ConflictsPending}, nil
}

func (s *Service) refuseMove(
	all tree,
	child Folder,
	target Folder,
) error {
	if child.Key == target.Key {
		return RefusedError{Reason: selfParentRefusal}
	}
	if target.Kind == KindPlaceholder {
		return RefusedError{Reason: notCheckedOutRefusal}
	}
	if all.hasOwnedChild(child.Key) {
		return RefusedError{Reason: childrenRefusal}
	}
	if child.Locked {
		return RefusedError{Reason: lockedRefusal}
	}
	if child.Busy {
		return BusyError{Key: child.Key}
	}
	if target.Root != child.Root {
		return RefusedError{Reason: crossContextRefusal}
	}
	return s.refuseWorking(child)
}

func (s *Service) refuseWorking(child Folder) error {
	running, err := s.deps.Threads.Running(child.Key)
	if err != nil {
		return fmt.Errorf("integrate: threads of %s: %w", child.Key, err)
	}
	if running {
		return RefusedError{Reason: workingRefusal}
	}
	return nil
}

func (s *Service) replay(
	space string,
	child Folder,
	target Folder,
	current Folder,
) (
	outcome merge.Outcome,
	err error,
) {
	tip, err := s.output(target.Path, "rev-parse", "HEAD")
	if err != nil {
		return merge.Outcome{}, fmt.Errorf("integrate: new parent tip: %w", err)
	}
	base, err := s.replayBase(child, current, tip)
	if err != nil {
		return merge.Outcome{}, err
	}
	outcome, err = s.deps.Merging.Reparent(merge.ReparentRequest{
		Dir:    child.Path,
		NewTip: tip,
		Base:   base,
		Branch: child.Branch,
	})
	if err != nil {
		return merge.Outcome{}, fmt.Errorf("integrate: reparent %s: %w", child.Key, err)
	}
	if err = s.deps.Folders.Move(space, child.Key, target.Key); err != nil {
		return merge.Outcome{}, fmt.Errorf("integrate: move %s: %w", child.Key, err)
	}
	return outcome, nil
}

func (s *Service) replayBase(
	child Folder,
	current Folder,
	tip string,
) (
	base string,
	err error,
) {
	if current.Branch != "" {
		if base, err = s.output(child.Path, "merge-base", current.Branch, child.Branch); err == nil {
			return base, nil
		}
	}
	base, err = s.output(child.Path, "merge-base", tip, child.Branch)
	if err != nil {
		return "", fmt.Errorf("integrate: replay base: %w", err)
	}
	return base, nil
}

func reparentJob(child Folder) job {
	return job{kind: reparentKind, label: reparentLabel, busy: reparentBusy, keys: []string{child.Key}}
}

func (s *Service) output(
	dir string,
	args ...string,
) (
	text string,
	err error,
) {
	result, err := s.deps.Git.Run(dir, args...)
	if err != nil {
		return "", fmt.Errorf("%s: %w", args[0], err)
	}
	if err = cli.RequireSuccess(args[0], result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}
