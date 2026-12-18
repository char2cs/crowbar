package folder

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	opProcess = "process"
	opFs      = "fs"
)

type Git struct {
	runner Runner
	lister Lister
}

func NewGit(
	runner Runner,
	lister Lister,
) Git {
	return Git{runner: runner, lister: lister}
}

func (g Git) Verify(dir string) error {
	result, err := g.runner.Run(dir, "rev-parse", "--git-dir")
	if err != nil {
		return denial(err, opProcess)
	}
	if result.ExitCode != 0 {
		return folder.NotRepositoryError{Dir: dir}
	}
	return nil
}

func (g Git) Worktrees(repo string) (
	worktrees []folder.Worktree,
	err error,
) {
	entries, err := g.lister.List(repo)
	if err != nil {
		return nil, denial(err, opProcess)
	}
	worktrees = make([]folder.Worktree, 0, len(entries))
	for _, entry := range entries {
		worktrees = append(worktrees, folder.Worktree{Path: entry.Path, Branch: entry.Branch})
	}
	return worktrees, nil
}

func denial(
	err error,
	op string,
) error {
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindNeedsApproval {
		return folder.DeniedError{Op: op}
	}
	return err
}
