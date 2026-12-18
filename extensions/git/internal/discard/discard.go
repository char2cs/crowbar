package discard

import (
	"fmt"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	discardplan "github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/value"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"slices"
)

const (
	operationKind  = "git.discard"
	operationLabel = "Discard worktree"
)

func (s *Service) Discard(req request.Request) error {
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

func (s *Service) checkedDiscard(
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
	if finishErr := operation.Finish(cause); finishErr != nil {
		s.deps.Logger.Warn("discard: finish operation (continuing): " + finishErr.Error())
	}
	return cause
}

func (s *Service) execute(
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

func (s *Service) teardownOf(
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
		td.Owned, td.Forced = folder.Path, !folder.Locked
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

func (s *Service) teardowns(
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

func (s *Service) discardAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := value.DecodeValues[value.DiscardValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	err = s.Discard(request.Request{
		Space:      call.SpaceID,
		Key:        ownedKey(call),
		Consent:    request.Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return guest.ActionResult{}, fault.ActionError(err)
	}
	return guest.ActionResult{}, nil
}

const retryNeedsFolder = "retry needs the folder to repair"

func (s *Service) Retry(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return guest.ActionResult{}, guest.Invalid(retryNeedsFolder)
	}
	values, err := value.DecodeValues[value.DiscardValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	err = s.Discard(request.Request{
		Space:      call.SpaceID,
		Key:        call.RetryOf,
		Consent:    request.Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return guest.ActionResult{}, fault.ActionError(err)
	}
	return guest.ActionResult{}, nil
}

func (s *Service) refuseWorking(scope []tree.Folder) error {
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

const (
	branchCommand = "branch"
	forceDelete   = "-D"
)

func (s *Service) tearDown(
	space string,
	td discardplan.Teardown,
) error {
	if err := s.deleteThreads(td.Folder.Key); err != nil {
		return err
	}
	if err := s.deps.Folders.Remove(space, td.Folder.Key); err != nil {
		return fmt.Errorf("discard: remove %s: %w", td.Folder.Key, err)
	}
	s.removeCheckout(td)
	return nil
}

func (s *Service) deleteThreads(folder string) error {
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

func (s *Service) removeCheckout(td discardplan.Teardown) {
	root, path := td.Folder.Root, td.Folder.Path
	if path == "" {
		return
	}
	s.removeWorktree(td, root, path)
	if td.Reattach != "" {
		s.deps.Worktrees.ReattachMain(root, td.Reattach)
	}
	if td.Drop != "" {
		s.dropBranch(root, td.Drop)
	}
}

func (s *Service) dropBranch(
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

func (s *Service) removeWorktree(
	td discardplan.Teardown,
	root string,
	path string,
) {
	if td.Forced {
		s.deps.Worktrees.ForceRemove(root, path)
		return
	}
	s.deps.Worktrees.Remove(root, path)
}

func (s *Service) listAll(space string) (
	all []tree.Folder,
	err error,
) {
	all, err = s.deps.Folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("discard: list folders: %w", err)
	}
	return all, nil
}
