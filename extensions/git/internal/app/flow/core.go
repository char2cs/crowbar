package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wireforge "github.com/char2cs/crowbar/extensions/git/internal/wire/forge"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/git/port"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	worktreeport "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type Core struct {
	runner    *cli.Runner
	removable worktreeport.Roots
	removals  *worktree.Service
	Git       gitport.Shell
	Worktrees *worktree.Service
	merge     merge.Service
	forge     *wireforge.Instance
	Status    *status.Reader
	Diff      *diff.Reader
	Search    *search.Reader
	Sides     *side.Reader
}

func NewCore(
	p port.Set,
	calls *appsession.Session,
) Core {
	runner := cli.New(p.Process, p.Clock, p.Files)
	git := wiregit.NewGit(runner)
	files := wiregit.NewFiles(p.Files)
	roots := wiregit.NewRoots(calls.Current, space.Roots{Spaces: p.Spaces})
	removable := wiregit.NewRoots(calls.Current, space.OwnedRoots{Space: space.Roots{Spaces: p.Spaces}, Folders: p.FolderReader})
	checkouts := wiregit.NewWorktree(runner)
	return Core{
		runner:    runner,
		removable: removable,
		removals:  worktree.New(checkouts, p.Logger, removable),
		Git:       git,
		Worktrees: worktree.New(checkouts, p.Logger, roots),
		merge:     merge.New(git, files, p.Logger),
		forge:     wireforge.New(wireforge.Deps{Exec: runner, Clock: p.Clock, Debug: p.Logger, Fetcher: p.Fetcher}),
		Status:    status.New(git),
		Diff:      diff.New(git),
		Search:    search.New(git),
		Sides:     side.New(git, space.WorkingSide{Files: side.NewFileWorking(git, files), Git: side.NewGitWorking(git)}),
	}
}
