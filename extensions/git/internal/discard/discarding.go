package discard

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	discardplan "github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/submission"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	operationKind  = "git.discard"
	operationLabel = "Discard worktree"
	keptReason     = "Could not remove %s: %s"
)

func (s *discarding) Discard(req request.Request) error {
	all, err := s.listAll(req.Space)
	if err != nil {
		return err
	}
	p, err := discardplan.DiscardPlan(all, req.Key)
	if err != nil {
		return err
	}
	if err = s.refuseWorking(p.Scope); err != nil {
		return err
	}
	if err = refuseBusy(p.Scope); err != nil {
		return err
	}
	tds, err := s.teardowns(p.Doomed, req.DropKey())
	if err != nil {
		return err
	}
	if req.Unchecked() || !discardplan.HasCheck(tds) {
		return s.execute(req.Space, p, tds)
	}
	return s.checkedDiscard(req, p, tds)
}

func (s *discarding) checkedDiscard(
	req request.Request,
	p discardplan.Plan,
	tds []discardplan.Teardown,
) error {
	if err := s.refuseLoss(tds); err != nil {
		return err
	}
	operation, err := s.deps.Operations.Start(operationKind, operationLabel, req.Key)
	if err != nil {
		return fmt.Errorf("discard: start operation: %w", err)
	}
	operation.SaveState(request.CheckedJSON)
	cause := s.execute(req.Space, p, tds)
	if cause != nil {
		operation.SaveState(request.RecheckJSON)
	}
	if finishErr := operation.Finish(cause); finishErr != nil {
		s.deps.Logger.Warn("discard: finish operation (continuing): " + finishErr.Error())
	}
	return cause
}

func (s *discarding) execute(
	space string,
	p discardplan.Plan,
	tds []discardplan.Teardown,
) error {
	if err := s.reparentSurvivors(space, p); err != nil {
		return err
	}
	for _, td := range tds {
		if err := s.tearDown(space, td); err != nil {
			return err
		}
	}
	return nil
}

func (s *discarding) teardownOf(
	folder tree.Folder,
	dropKey string,
) (
	td discardplan.Teardown,
	err error,
) {
	td.Folder = folder
	if folder.Path == "" {
		return td, nil
	}
	if s.deps.Ownership.Owns(folder.Path) {
		td.Owned = folder.Path
	}
	if folder.Branch == "" {
		return td, nil
	}
	defaultBranch, err := s.deps.Repos.DefaultBranch(folder.Root)
	if err != nil {
		return discardplan.Teardown{}, fmt.Errorf("discard: default branch of %s: %w", folder.Root, err)
	}
	if folder.Branch == defaultBranch {
		td.Reattach = folder.Branch
		return td, nil
	}
	if folder.Key == dropKey && !folder.Locked {
		td.Drop = folder.Branch
	}
	return td, nil
}

func (s *discarding) teardowns(
	doomed []tree.Folder,
	dropKey string,
) (
	tds []discardplan.Teardown,
	err error,
) {
	for _, folder := range doomed {
		td, err := s.teardownOf(folder, dropKey)
		if err != nil {
			return nil, err
		}
		tds = append(tds, td)
	}
	return tds, nil
}

func (s *discarding) discardAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := submission.DecodeValues[submission.DiscardValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	err = s.Discard(request.Request{
		Space:      call.SpaceID,
		Key:        ownedKey(call),
		Consent:    request.Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return answer.ActionResult{}, fault.ActionError(err)
	}
	return answer.ActionResult{}, nil
}

const retryNeedsFolder = "retry needs the folder to repair"

func (s *discarding) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return answer.ActionResult{}, problem.Invalid(retryNeedsFolder)
	}
	values, err := submission.DecodeValues[submission.DiscardValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	err = s.Discard(request.Request{
		Space:      call.SpaceID,
		Key:        call.RetryOf,
		Consent:    request.Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return answer.ActionResult{}, fault.ActionError(err)
	}
	return answer.ActionResult{}, nil
}

func (s *discarding) refuseWorking(scope []tree.Folder) error {
	for _, folder := range scope {
		if folder.Kind == tree.KindUser {
			continue
		}
		threads, err := s.deps.Threads.List(folder.Key)
		if err != nil {
			return fmt.Errorf("discard: list threads of %s: %w", folder.Key, err)
		}
		if slices.ContainsFunc(threads, isRunning) {
			return fault.ErrWorking
		}
	}
	return nil
}

func isRunning(thread tree.Thread) bool {
	return thread.Running
}

func refuseBusy(scope []tree.Folder) error {
	for _, folder := range scope {
		if folder.Busy {
			return fault.BusyError{Key: folder.Key}
		}
	}
	return nil
}

type discarding struct {
	deps Deps
}

func New(deps Deps) Service {
	return &discarding{deps: deps}
}

const (
	branchCommand = "branch"
	forceDelete   = "-D"
)

func (s *discarding) tearDown(
	space string,
	td discardplan.Teardown,
) error {
	if err := s.removeCheckout(td); err != nil {
		return err
	}
	if err := s.deleteThreads(td.Folder.Key); err != nil {
		return err
	}
	if err := s.forgetNote(space, td.Folder.Path); err != nil {
		return err
	}
	if err := s.deps.Folders.Remove(space, td.Folder.Key); err != nil {
		return fmt.Errorf("discard: remove %s: %w", td.Folder.Key, err)
	}
	return nil
}

func (s *discarding) deleteThreads(folder string) error {
	threads, err := s.deps.Threads.List(folder)
	if err != nil {
		return fmt.Errorf("discard: list threads of %s: %w", folder, err)
	}
	for _, thread := range threads {
		if err = s.deps.Threads.Delete(thread.ID); err != nil {
			return fmt.Errorf("discard: delete thread %s: %w", thread.ID, err)
		}
	}
	return nil
}

func (s *discarding) removeCheckout(td discardplan.Teardown) error {
	root, path := td.Folder.Root, td.Folder.Path
	if path == "" {
		return nil
	}
	if err := s.removeOwned(td); err != nil {
		return err
	}
	if td.Reattach != "" {
		s.deps.Worktrees.ReattachMain(root, td.Reattach)
	}
	if td.Drop != "" {
		s.dropBranch(root, td.Drop)
	}
	return nil
}

func (s *discarding) removeOwned(td discardplan.Teardown) error {
	if td.Owned == "" {
		return nil
	}
	if err := s.deps.Worktrees.ForceRemove(td.Folder.Root, td.Owned); err != nil {
		return s.kept(td.Folder, err)
	}
	return nil
}

func (s *discarding) kept(
	folder tree.Folder,
	cause error,
) error {
	s.deps.Logger.Warn("discard: remove the worktree of " + folder.Key + ": " + cause.Error())
	return problem.Failed(fmt.Sprintf(keptReason, folder.Label, wording.Readable(cause)))
}

func (s *discarding) dropBranch(
	repo string,
	branch string,
) {
	result, err := s.deps.Git.Run(repo, branchCommand, forceDelete, branch)
	if err == nil {
		err = cli.RequireSuccess("branch -D", result)
	}
	if err != nil {
		s.deps.Logger.Warn("discard: branch delete failed (continuing): " + err.Error())
	}
}

func (s *discarding) listAll(space string) (
	all []tree.Folder,
	err error,
) {
	all, err = s.deps.Folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("discard: list folders: %w", err)
	}
	return all, nil
}

func (s *discarding) forgetNote(
	space string,
	path string,
) error {
	if path == "" {
		return nil
	}
	if err := s.deps.Checkouts.Forget(space, path); err != nil {
		return fmt.Errorf("discard: forget the checkout at %s: %w", path, err)
	}
	return nil
}
