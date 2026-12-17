package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wireforge "github.com/char2cs/crowbar/extensions/git/internal/wire/forge"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type core struct {
	runner    *cli.Runner
	roots     worktree.Roots
	git       *wiregit.Git
	worktrees *worktree.Service
	merge     *merge.Service
	forge     *wireforge.Instance
	status    *status.Reader
	diff      *diff.Reader
	search    *search.Reader
	sides     *side.Reader
}

func newCore(
	p ports,
	calls *session,
) core {
	runner := cli.New(p.process, p.clock, p.files)
	git := wiregit.NewGit(runner)
	files := wiregit.NewFiles(p.files)
	roots := wiregit.NewRoots(calls.Current, spaceRoots{spaces: p.spaces, folders: p.folders})
	return core{
		runner:    runner,
		roots:     roots,
		git:       git,
		worktrees: worktree.New(wiregit.NewWorktree(runner), p.logger, roots),
		merge:     merge.New(git, files, p.logger),
		forge:     wireforge.New(wireforge.Deps{Exec: runner, Clock: p.clock, Debug: p.logger, Fetcher: p.fetcher}),
		status:    status.New(git),
		diff:      diff.New(git),
		search:    search.New(git),
		sides:     side.New(git, workingSide{files: side.NewFileWorking(git, files), git: side.NewGitWorking(git)}),
	}
}
