package remote

import (
	"errors"
	"fmt"
	"strings"

	remote "github.com/char2cs/crowbar/extensions/git/internal/schedule/remote"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

const (
	dirtyChanges = "your local changes"
	dirtyStash   = "please commit or stash"
)

type Git struct {
	Runner wiregit.Runner
}

func (g Git) Fetch(
	cwd string,
	branch string,
) error {
	return g.require("fetch", cli.Request{Cwd: cwd, Args: []string{"fetch", "origin", branch}, Timeout: cli.TimeoutFetch})
}

func (g Git) FastForward(
	cwd string,
	ref string,
) error {
	err := g.require("merge --ff-only", cli.Request{Cwd: cwd, Args: []string{"merge", "--ff-only", ref}})
	var failed *cli.GitError
	if errors.As(err, &failed) && isDirty(failed.Message) {
		return remote.DirtyTreeError{Cwd: cwd}
	}
	return err
}

func (g Git) require(
	op string,
	req cli.Request,
) error {
	req.Template = cli.TemplateGit
	result, err := g.Runner.Run(req)
	if err != nil {
		return fmt.Errorf("schedule: %s: %w", op, err)
	}
	return cli.RequireSuccess(op, result)
}

func isDirty(message string) bool {
	lower := strings.ToLower(message)
	return strings.Contains(lower, dirtyChanges) || strings.Contains(lower, dirtyStash)
}
