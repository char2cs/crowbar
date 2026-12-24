package reparent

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
	move "github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type reparenter struct {
	session run.Session
}

func New(session run.Session) Runner {
	return &reparenter{session: session}
}

const (
	Kind             = "git.reparent"
	reparentLabel    = "Move branch"
	reparentBusy     = "Moving"
	reparentStranded = "The branch was moved, but its row could not be updated"

	notCheckedOutRefusal = "That branch hasn't been checked out yet — try again once it has"
	crossContextRefusal  = "A row stays in the project home or the repo it belongs to"
	selfParentRefusal    = "cannot reparent a workspace onto itself"
	childrenRefusal      = "child has children"
	workingRefusal       = "workspace has a working chat"
	lockedRefusal        = "workspace is locked"
	notMovableRefusal    = "This row cannot be moved."
)

func (s *reparenter) Reparent(req Request) (
	result Result,
	err error,
) {
	all, err := s.session.Tree(req.Space)
	if err != nil {
		return Result{}, err
	}
	child, found := all.Find(req.Key)
	if !found || child.Kind != kind.Worktree {
		return Result{}, refuse.Error{Reason: notMovableRefusal}
	}
	target, found := all.Find(req.ToOwnedKey)
	if !found {
		return Result{}, refuse.Error{Reason: crossContextRefusal}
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

func (s *reparenter) runReparent(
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
	err = s.session.Finish(space, j, operation, lifecycle.NoteFor(outcome), err)
	if err != nil {
		return Result{}, err
	}
	return Result{Moved: true, ConflictsPending: outcome.ConflictsPending}, nil
}

func (s *reparenter) refuseMove(
	all lifecycle.Tree,
	child kind.Folder,
	target kind.Folder,
) error {
	if child.Key == target.Key {
		return refuse.Error{Reason: selfParentRefusal}
	}
	if target.Kind == kind.Placeholder {
		return refuse.Error{Reason: notCheckedOutRefusal}
	}
	if all.HasOwnedChild(child.Key) {
		return refuse.Error{Reason: childrenRefusal}
	}
	if child.Locked {
		return refuse.Error{Reason: lockedRefusal}
	}
	if child.Busy {
		return refuse.BusyError{Key: child.Key}
	}
	if target.Root != child.Root {
		return refuse.Error{Reason: crossContextRefusal}
	}
	return s.refuseWorking(child)
}

func (s *reparenter) refuseWorking(child kind.Folder) error {
	running, err := s.session.Deps().Threads.Running(child.Key)
	if err != nil {
		return fmt.Errorf("integrate: threads of %s: %w", child.Key, err)
	}
	if running {
		return refuse.Error{Reason: workingRefusal}
	}
	return nil
}

func (s *reparenter) replay(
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

func (s *reparenter) replayBase(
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
	return lifecycle.Job{
		Kind:     Kind,
		Label:    reparentLabel,
		Busy:     reparentBusy,
		Stranded: reparentStranded,
		Keys:     []string{child.Key},
	}
}

func (s *reparenter) output(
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

func (s *reparenter) ReparentAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := input.DecodeValues[reparentValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	_, err = s.Reparent(Request{
		Space:      call.SpaceID,
		Key:        input.OwnedKey(call),
		ToOwnedKey: values.ToOwnedKey,
	})
	if err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
