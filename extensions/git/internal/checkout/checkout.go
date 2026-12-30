package checkout

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	"github.com/char2cs/crowbar/extensions/guest/codec"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/route"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

const (
	Interface = "crowbar:repository/checkouts"

	unreadable = "the arguments are not the JSON this function takes"
)

type checkout struct {
	deps Deps
}

func New(deps Deps) Service {
	deps.Git = Hookless(deps.Git)
	return &checkout{deps: deps}
}

func (c *checkout) Serves() (
	serves map[slot.ServeKey]route.ServeFunc,
) {
	serves = map[slot.ServeKey]route.ServeFunc{}
	for function, handler := range map[string]route.ServeFunc{
		"list-repositories":      answering(c.list),
		"which-repository":       answering(c.which),
		"check-out-pull-request": answering(c.checkOut),
		"remove-checkout":        answering(c.remove),
		"new-branch":             answering(c.newBranch),
		"commit-and-push":        answering(c.commitAndPush),
	} {
		serves[slot.ServeKey{Interface: Interface, Function: function}] = handler
	}
	return serves
}

func answering[Q, R any](
	act func(
		space string,
		asked Q,
	) (
		made R,
		err error,
	),
) route.ServeFunc {
	return func(
		call invocation.Call,
		args string,
	) (
		result string,
		err error,
	) {
		var asked Q
		if err = codec.DecodeJSON([]byte(args), &asked); err != nil {
			return "", problem.Invalid(unreadable)
		}
		made, err := act(call.SpaceID, asked)
		if err != nil {
			return "", said(err)
		}
		encoded, err := codec.EncodeJSON(made)
		if err != nil {
			return "", fmt.Errorf("checkout: encode the answer: %w", err)
		}
		return string(encoded), nil
	}
}

func remoteSite() fault.Site {
	return fault.Site{Name: "The remote", Tool: "git"}
}

func said(cause error) error {
	failure := problem.AsError(cause)
	failure.Message = wording.Readable(cause)
	return failure
}

func (c *checkout) git(
	dir string,
	args ...string,
) (
	out string,
	err error,
) {
	return c.ran(cli.Request{Template: cli.TemplateGit, Cwd: dir, Args: args})
}

func (c *checkout) ran(req cli.Request) (
	out string,
	err error,
) {
	result, err := c.deps.Git.Run(req)
	if err != nil {
		return "", err
	}
	if told, found := fault.Told(remoteSite(), result.Stderr); found && result.ExitCode != 0 {
		return "", told
	}
	if err = cli.RequireSuccess("git", result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (c *checkout) holds(
	dir string,
	args ...string,
) (
	yes bool,
	err error,
) {
	result, err := c.deps.Git.Run(cli.Request{Template: cli.TemplateGit, Cwd: dir, Args: args})
	if err != nil {
		return false, err
	}
	return result.ExitCode == 0, nil
}
