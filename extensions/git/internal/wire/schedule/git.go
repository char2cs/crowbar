package schedule

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

const (
	dirtyChanges = "your local changes"
	dirtyStash   = "please commit or stash"
)

type git struct {
	runner wiregit.Runner
}

func (g git) Fetch(
	cwd string,
	branch string,
) error {
	return g.require("fetch", cli.Request{Cwd: cwd, Args: []string{"fetch", "origin", branch}, Timeout: cli.TimeoutFetch})
}

func (g git) FastForward(
	cwd string,
	ref string,
) error {
	err := g.require("merge --ff-only", cli.Request{Cwd: cwd, Args: []string{"merge", "--ff-only", ref}})
	var failed *cli.GitError
	if errors.As(err, &failed) && isDirty(failed.Message) {
		return schedule.DirtyTreeError{Cwd: cwd}
	}
	return err
}

func (g git) require(
	op string,
	req cli.Request,
) error {
	req.Template = cli.TemplateGit
	result, err := g.runner.Run(req)
	if err != nil {
		return fmt.Errorf("schedule: %s: %w", op, err)
	}
	return cli.RequireSuccess(op, result)
}

func isDirty(message string) bool {
	lower := strings.ToLower(message)
	return strings.Contains(lower, dirtyChanges) || strings.Contains(lower, dirtyStash)
}
