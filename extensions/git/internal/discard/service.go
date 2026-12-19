package discard

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	discardplan "github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

type Service struct {
	deps Deps
}

func New(deps Deps) *Service {
	return &Service{deps: deps}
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
