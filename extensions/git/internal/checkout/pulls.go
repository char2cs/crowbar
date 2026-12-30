package checkout

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/request"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	noNumber    = "which one? Give its number"
	fromAFork   = "#%d comes from a fork, so it is not checked out: its directory could start programs. Read it with get-pull-request."
	notMadeByUs = "%s is not a checkout these functions made"

	githubHead = "refs/pull/%d/head"
	gitlabHead = "refs/merge-requests/%d/head"
	keptHead   = "refs/crowbar/pull/%d"
	pathHint   = "pr-%d"
)

func (c *checkout) checkOut(
	space string,
	asked request.Numbered,
) (
	made record.Checkout,
	err error,
) {
	if asked.Number <= 0 {
		return made, problem.Invalid(noNumber)
	}
	found, err := c.deps.Finder.Named(space, asked.Repository)
	if err != nil {
		return made, err
	}
	branch, err := c.ownBranch(found, asked.Number)
	if err != nil {
		return made, err
	}
	commit, err := c.fetched(found, asked.Number)
	if err != nil {
		return made, err
	}
	path, err := c.deps.Allocator.AllocatePath(space, fmt.Sprintf(pathHint, asked.Number))
	if err != nil {
		return made, fmt.Errorf("checkout: allocate a path: %w", err)
	}
	held := note.Note{Path: path, Root: found.Root, Branch: branch, Commit: commit, Detached: true}
	if err = c.stand(space, held); err != nil {
		return made, err
	}
	return record.Checkout{Path: path, Branch: branch, Commit: commit, Repository: found.Slug}, nil
}

func (c *checkout) ownBranch(
	found locate.Repository,
	number int,
) (
	branch string,
	err error,
) {
	forge, err := c.deps.Open(found)
	if err != nil {
		return "", err
	}
	pull, err := forge.PullRequest(number)
	if err != nil {
		return "", err
	}
	if pull.Fork {
		return "", problem.Refused(fmt.Sprintf(fromAFork, number))
	}
	return pull.Branch, nil
}

func (c *checkout) fetched(
	found locate.Repository,
	number int,
) (
	commit string,
	err error,
) {
	remote := githubHead
	if found.Kind == kind.GitLab {
		remote = gitlabHead
	}
	local := fmt.Sprintf(keptHead, number)
	spec := "+" + fmt.Sprintf(remote, number) + ":" + local
	_, err = c.ran(cli.Request{
		Template: cli.TemplateGit,
		Cwd:      found.Root,
		Args:     []string{"fetch", "--no-tags", "origin", spec},
		Timeout:  cli.TimeoutFetch,
	})
	if err != nil {
		return "", err
	}
	return c.git(found.Root, "rev-parse", local)
}

func (c *checkout) stand(
	space string,
	held note.Note,
) error {
	if err := c.deps.Book.Put(space, held); err != nil {
		return err
	}
	err := c.deps.Worktrees.AddDetached(held.Root, held.Path, held.Commit)
	if err == nil {
		return nil
	}
	return errors.Join(err, c.deps.Book.Delete(space, held.Path))
}

func (c *checkout) noted(
	space string,
	path string,
) (
	held note.Note,
	err error,
) {
	held, found, err := c.deps.Book.Find(space, filepath.Clean(path))
	if err != nil {
		return held, err
	}
	if !found {
		return held, problem.Refused(fmt.Sprintf(notMadeByUs, path))
	}
	return held, nil
}

func (c *checkout) remove(
	space string,
	asked request.Path,
) (
	removed record.Removed,
	err error,
) {
	held, err := c.noted(space, asked.Path)
	if err != nil {
		return removed, err
	}
	if !held.Detached {
		return removed, problem.Refused(fmt.Sprintf(notMadeByUs, asked.Path))
	}
	if err = c.deps.Keeper.Drop(space, held); err != nil {
		return removed, err
	}
	return record.Removed{Path: held.Path}, nil
}
