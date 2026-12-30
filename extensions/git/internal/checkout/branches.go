package checkout

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/request"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	badName      = "%q can't be the name of a new branch"
	takenName    = "the branch %s already exists"
	noTitle      = "give the commit a title"
	movedAway    = "%s no longer stands on the work it was made from, so nothing was committed or pushed"
	switchedAway = "%s is on %s, not on %s it was made for, so nothing was committed or pushed"
	renameEntry  = "Branch: renamed refs/heads/%s to "
	mainRefused  = "%s is the main branch; nothing is committed or pushed to it here"
	nothingToDo  = "there is nothing to commit or push"
	movedRemote  = "Someone pushed to %s since this checkout was made. Nothing was overwritten."
	optionPrefix = "-"
	localRef     = "refs/heads/"
	trackingRef  = "refs/remotes/origin/"
	pushedRef    = "HEAD:refs/heads/"
	rejectedSign = "[rejected]"
)

func (c *checkout) newBranch(
	space string,
	asked request.Branch,
) (
	made record.Checkout,
	err error,
) {
	found, err := c.deps.Finder.Named(space, asked.Repository)
	if err != nil {
		return made, err
	}
	base := c.mainBranch(found.Root)
	if err = c.free(found, asked.Branch, base); err != nil {
		return made, err
	}
	path, err := c.deps.Rows.Make(space, found.Root, asked.Branch, base)
	if err != nil {
		return made, err
	}
	commit, err := c.git(path, "rev-parse", "HEAD")
	if err != nil {
		return made, err
	}
	held := note.Note{Path: path, Root: found.Root, Branch: asked.Branch, Commit: commit}
	if err = c.deps.Book.Put(space, held); err != nil {
		return made, err
	}
	return record.Checkout{Path: path, Branch: asked.Branch, Commit: commit, Repository: found.Name}, nil
}

func (c *checkout) free(
	found locate.Repository,
	branch string,
	base string,
) error {
	unusable := branch == "" || strings.HasPrefix(branch, optionPrefix)
	if unusable {
		return problem.Invalid(fmt.Sprintf(badName, branch))
	}
	if c.isMain(found.Root, branch) || branch == base {
		return problem.Invalid(fmt.Sprintf(takenName, branch))
	}
	valid, err := c.holds(found.Root, "check-ref-format", localRef+branch)
	if err != nil {
		return err
	}
	if !valid {
		return problem.Invalid(fmt.Sprintf(badName, branch))
	}
	return c.untaken(found.Root, branch)
}

func (c *checkout) untaken(
	root string,
	branch string,
) error {
	for _, prefix := range []string{localRef, trackingRef} {
		taken, err := c.holds(root, "show-ref", "--verify", "--quiet", prefix+branch)
		if err != nil {
			return err
		}
		if taken {
			return problem.Invalid(fmt.Sprintf(takenName, branch))
		}
	}
	return nil
}

func (c *checkout) commitAndPush(
	space string,
	asked request.Commit,
) (
	made record.Checkout,
	err error,
) {
	held, err := c.noted(space, asked.Path)
	if err != nil {
		return made, err
	}
	if asked.Title == "" {
		return made, problem.Invalid(noTitle)
	}
	held.Branch, err = c.standing(held)
	if err != nil {
		return made, err
	}
	if c.isMain(held.Root, held.Branch) {
		return made, problem.Refused(fmt.Sprintf(mainRefused, held.Branch))
	}
	head, err := c.committed(held, asked)
	if err != nil {
		return made, err
	}
	if err = c.push(held); err != nil {
		return made, err
	}
	found, err := c.slugOf(space, held.Root)
	if err != nil {
		return made, err
	}
	held.Commit = head
	if err = c.deps.Book.Put(space, held); err != nil {
		return made, err
	}
	return record.Checkout{Path: held.Path, Branch: held.Branch, Commit: head, Repository: found}, nil
}

func (c *checkout) committed(
	held note.Note,
	asked request.Commit,
) (
	head string,
	err error,
) {
	if _, err = c.git(held.Path, "add", "--all"); err != nil {
		return "", err
	}
	unchanged, err := c.holds(held.Path, "diff", "--cached", "--quiet")
	if err != nil {
		return "", err
	}
	if !unchanged {
		err = c.commit(held.Path, asked)
	}
	if err != nil {
		return "", err
	}
	head, err = c.git(held.Path, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if unchanged && head == held.Commit {
		return "", problem.Invalid(nothingToDo)
	}
	return head, nil
}

func (c *checkout) commit(
	dir string,
	asked request.Commit,
) error {
	message := strings.TrimSpace(asked.Title + "\n\n" + asked.Text)
	_, err := c.ran(cli.Request{
		Template: cli.TemplateGit,
		Cwd:      dir,
		Args:     []string{"commit", "--file=-"},
		Stdin:    []byte(message),
	})
	return err
}

func (c *checkout) push(held note.Note) error {
	result, err := c.deps.Git.Run(cli.Request{
		Template: cli.TemplateGit,
		Cwd:      held.Path,
		Args:     []string{"push", "origin", pushedRef + held.Branch},
		Timeout:  cli.TimeoutFetch,
	})
	if err != nil {
		return err
	}
	if result.ExitCode == 0 {
		return nil
	}
	if told, found := fault.Told(remoteSite(), result.Stderr); found {
		return told
	}
	if strings.Contains(result.Stderr, rejectedSign) {
		return problem.Conflict(fmt.Sprintf(movedRemote, held.Branch))
	}
	return cli.RequireSuccess("push", result)
}

func (c *checkout) slugOf(
	space string,
	root string,
) (
	slug string,
	err error,
) {
	all, err := c.deps.Finder.All(space)
	if err != nil {
		return "", err
	}
	for _, found := range all {
		if found.Root == root {
			return found.Name, nil
		}
	}
	return "", nil
}

func (c *checkout) standing(held note.Note) (
	branch string,
	err error,
) {
	branch, err = c.current(held)
	if err != nil {
		return "", err
	}
	descends, err := c.holds(held.Path, "merge-base", "--is-ancestor", held.Commit, "HEAD")
	if err != nil {
		return "", err
	}
	if !descends {
		return "", problem.Refused(fmt.Sprintf(movedAway, held.Path))
	}
	return branch, nil
}

func (c *checkout) current(held note.Note) (
	branch string,
	err error,
) {
	on, err := c.holds(held.Path, "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		return "", err
	}
	if held.Detached && !on {
		return held.Branch, nil
	}
	if held.Detached || !on {
		return "", problem.Refused(fmt.Sprintf(movedAway, held.Path))
	}
	return c.renamed(held)
}

func (c *checkout) renamed(held note.Note) (
	branch string,
	err error,
) {
	ref, err := c.git(held.Path, "symbolic-ref", "HEAD")
	if err != nil {
		return "", err
	}
	branch = strings.TrimPrefix(ref, localRef)
	if branch == held.Branch {
		return branch, nil
	}
	history, err := c.git(held.Path, "reflog", "show", "--format=%gs", ref)
	if err != nil {
		return "", err
	}
	if !strings.Contains(history, fmt.Sprintf(renameEntry, held.Branch)) {
		return "", problem.Refused(fmt.Sprintf(switchedAway, held.Path, branch, held.Branch))
	}
	return branch, nil
}
