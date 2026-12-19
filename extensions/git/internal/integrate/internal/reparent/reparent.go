package reparent

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

const (
	Kind          = "git.reparent"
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

func (s *Reparenter) Reparent(req Request) (
	result Result,
	err error,
) {
	all, err := s.session.Tree(req.Space)
	if err != nil {
		return Result{}, err
	}
	child, found := all.Find(req.Key)
	if !found || child.Kind != kind.Worktree {
		return Result{}, refuse.RefusedError{Reason: notMovableRefusal}
	}
	target, found := all.Find(req.ToOwnedKey)
	if !found {
		return Result{}, refuse.RefusedError{Reason: crossContextRefusal}
	}
	current, hasCurrent := all.OwnedParent(child)
	if hasCurrent && current.Key == target.Key {
		return Result{}, nil
	}
	if err = s.refuseMove(all, child, target); err != nil {
		return Result{}, err
	}
	return s.runReparent(req.Space, child, target, current)
}

func (s *Reparenter) runReparent(
	space string,
	child kind.Folder,
	target kind.Folder,
	current kind.Folder,
) (
	result Result,
	err error,
) {
	j := reparentJob(child)
	operation, err := s.session.Open(space, j)
	if err != nil {
		return Result{}, err
	}
	outcome, err := s.replay(space, child, target, current)
	err = s.session.Finish(space, j, operation, combine.NoteFor(outcome), err)
	if err != nil {
		return Result{}, err
	}
	return Result{Moved: true, ConflictsPending: outcome.ConflictsPending}, nil
}

func (s *Reparenter) refuseMove(
	all lifecycle.Tree,
	child kind.Folder,
	target kind.Folder,
) error {
	if child.Key == target.Key {
		return refuse.RefusedError{Reason: selfParentRefusal}
	}
	if target.Kind == kind.Placeholder {
		return refuse.RefusedError{Reason: notCheckedOutRefusal}
	}
	if all.HasOwnedChild(child.Key) {
		return refuse.RefusedError{Reason: childrenRefusal}
	}
	if child.Locked {
		return refuse.RefusedError{Reason: lockedRefusal}
	}
	if child.Busy {
		return refuse.BusyError{Key: child.Key}
	}
	if target.Root != child.Root {
		return refuse.RefusedError{Reason: crossContextRefusal}
	}
	return s.refuseWorking(child)
}

func (s *Reparenter) refuseWorking(child kind.Folder) error {
	running, err := s.session.Deps().Threads.Running(child.Key)
	if err != nil {
		return fmt.Errorf("integrate: threads of %s: %w", child.Key, err)
	}
	if running {
		return refuse.RefusedError{Reason: workingRefusal}
	}
	return nil
}

func (s *Reparenter) replay(
	space string,
	child kind.Folder,
	target kind.Folder,
	current kind.Folder,
) (
	outcome plan.Outcome,
	err error,
) {
	tip, err := s.output(target.Path, "rev-parse", "HEAD")
	if err != nil {
		return plan.Outcome{}, fmt.Errorf("integrate: new parent tip: %w", err)
	}
	base, err := s.replayBase(child, current, tip)
	if err != nil {
		return plan.Outcome{}, err
	}
	outcome, err = s.session.Deps().Merging.Reparent(move.ReparentRequest{
		Dir:    child.Path,
		NewTip: tip,
		Base:   base,
		Branch: child.Branch,
	})
	if err != nil {
		return plan.Outcome{}, fmt.Errorf("integrate: reparent %s: %w", child.Key, err)
	}
	if err = s.session.Deps().Folders.Move(space, child.Key, target.Key); err != nil {
		return plan.Outcome{}, fmt.Errorf("integrate: move %s: %w", child.Key, err)
	}
	return outcome, nil
}

func (s *Reparenter) replayBase(
	child kind.Folder,
	current kind.Folder,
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

func reparentJob(child kind.Folder) lifecycle.Job {
	return lifecycle.Job{Kind: Kind, Label: reparentLabel, Busy: reparentBusy, Keys: []string{child.Key}}
}

func (s *Reparenter) output(
	dir string,
	args ...string,
) (
	text string,
	err error,
) {
	result, err := s.session.Deps().Git.Run(dir, args...)
	if err != nil {
		return "", fmt.Errorf("%s: %w", args[0], err)
	}
	if err = cli.RequireSuccess(args[0], result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}
