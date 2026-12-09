package discard

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	branchCommand = "branch"
	forceDelete   = "-D"
)

func (s *Service) tearDown(
	space string,
	td teardown,
) error {
	if err := s.deleteThreads(td.folder.Key); err != nil {
		return err
	}
	s.removeCheckout(td)
	if err := s.deps.Folders.Remove(space, td.folder.Key); err != nil {
		return fmt.Errorf("discard: remove %s: %w", td.folder.Key, err)
	}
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

func (s *Service) removeCheckout(td teardown) {
	root, path := td.folder.Root, td.folder.Path
	if path == "" {
		return
	}
	s.removeWorktree(td, root, path)
	if td.reattach != "" {
		s.deps.Worktrees.ReattachMain(root, td.reattach)
	}
	if td.drop != "" {
		s.dropBranch(root, td.drop)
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
	td teardown,
	root string,
	path string,
) {
	if td.forced {
		s.deps.Worktrees.ForceRemove(root, path)
		return
	}
	s.deps.Worktrees.Remove(root, path)
}
