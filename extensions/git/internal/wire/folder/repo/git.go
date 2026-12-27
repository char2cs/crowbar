package repo

import (
	"errors"

	folderfailure "github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	opProcess = "process"
	OpFs      = "fs"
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
	if problem.IsMissing(err) {
		return folderfailure.NotRepositoryError{Dir: dir}
	}
	if err != nil {
		return Denial(err, opProcess)
	}
	if result.ExitCode != 0 {
		return folderfailure.NotRepositoryError{Dir: dir}
	}
	return nil
}

func (g Git) Worktrees(repo string) (
	worktrees []folderrepo.Worktree,
	err error,
) {
	entries, err := g.lister.List(repo)
	if err != nil {
		return nil, Denial(err, opProcess)
	}
	worktrees = make([]folderrepo.Worktree, 0, len(entries))
	for _, entry := range entries {
		worktrees = append(worktrees, folderrepo.Worktree{
			Path:     entry.Path,
			Branch:   entry.Branch,
			Head:     entry.Head,
			Prunable: entry.Prunable,
			Locked:   entry.Locked,
		})
	}
	return worktrees, nil
}

func Denial(
	err error,
	op string,
) error {
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindNeedsApproval {
		return folderfailure.DeniedError{Op: op}
	}
	return err
}
