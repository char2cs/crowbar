package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space/held"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire"
	wireforge "github.com/char2cs/crowbar/extensions/git/internal/wire/forge"
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/port"
	"github.com/char2cs/crowbar/extensions/git/internal/workingside"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	worktreeport "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type Core struct {
	runner    cli.Runner
	removable worktreeport.Roots
	removals  *worktree.Service
	Git       gitport.Shell
	Worktrees *worktree.Service
	Stands    *worktree.Service
	Quiet     cli.Runner
	merge     merge.Service
	forge     *wireforge.Instance
	Status    *status.Reader
	Diff      diff.Reader
	Search    *search.Reader
	Sides     *side.Reader
	Listings  *held.Folders
}

func (c Core) Forget() {
	c.Listings.Release()
	c.ForgetPlaces()
}

func (c Core) ForgetPlaces() {
	c.Worktrees.Forget()
	c.removals.Forget()
	c.Stands.Forget()
}

func (c Core) Exec() run.Exec {
	return c.forge.Exec()
}

func (c Core) ToolCheck(sink toolcheck.FactSink) toolcheck.Checker {
	return c.forge.ToolCheck(sink)
}

func NewCore(
	p port.Set,
	calls appsession.Session,
) Core {
	runner := cli.New(p.Process, p.Clock, p.Files)
	git := wiregit.NewGit(runner)
	files := wiregit.NewFiles(p.Files)
	roots := wiregit.NewRoots(calls.Current, space.NewRoots(p.Spaces))
	removable := wiregit.NewRoots(calls.Current, space.NewOwnedRoots(space.NewRoots(p.Spaces), p.FolderReader))
	checkouts := wiregit.NewWorktree(runner)
	listings := held.New(p.FolderReader)
	owned := wiregit.NewOwnership(calls.Current, space.NewOwnedWorktrees(p.FolderReader, listings))
	quiet := checkout.Hookless(runner)
	noted := wiregit.NewNotedRoots(calls.Current, p.Checkouts)
	return Core{
		Stands:    worktree.New(wiregit.NewWorktree(quiet), p.Logger, noted, owned, files),
		Quiet:     quiet,
		Listings:  listings,
		runner:    runner,
		removable: removable,
		removals:  worktree.New(checkouts, p.Logger, removable, owned, files),
		Git:       git,
		Worktrees: worktree.New(checkouts, p.Logger, roots, owned, files),
		merge:     merge.New(git, files, p.Logger),
		forge:     wireforge.New(wireforge.Deps{Exec: runner, Clock: p.Clock, Debug: p.Logger, Fetcher: p.Fetcher}),
		Status:    status.New(git, p.Logger),
		Diff:      diff.New(git),
		Search:    search.New(git),
		Sides:     side.New(git, workingside.NewSide(side.NewFileWorking(git, files), side.NewGitWorking(git))),
	}
}
