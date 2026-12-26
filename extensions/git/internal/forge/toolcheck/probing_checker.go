package toolcheck

import (
	"errors"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	probeTimeout     = 5 * time.Second
	gitVersionPrefix = "git version "
)

type probingChecker struct {
	cli  run.Caller
	sink StatusSink
}

func NewChecker(
	exec run.Exec,
	sink StatusSink,
) Checker {
	return probingChecker{cli: run.NewCLIRunner(exec), sink: sink}
}

func (c probingChecker) Publish(cwd string) {
	if cwd == "" {
		return
	}
	lines := []StatusLine{}
	for _, probe := range []func(string) (StatusLine, error){c.git, c.forgeCLI(run.ToolGH), c.forgeCLI(run.ToolGlab)} {
		line, err := probe(cwd)
		if !unapproved(err) {
			lines = append(lines, line)
		}
	}
	c.sink.Status(lines)
}

func (c probingChecker) git(cwd string) (
	line StatusLine,
	err error,
) {
	out, err := c.cli.Run(probeCall(run.ToolGit, cwd, "--version"))
	if err != nil {
		return gitLine(toolReport{}), err
	}
	version := strings.TrimPrefix(strings.TrimSpace(out), gitVersionPrefix)
	return gitLine(toolReport{installed: true, version: version}), nil
}

func (c probingChecker) forgeCLI(tool string) func(string) (StatusLine, error) {
	return func(cwd string) (
		line StatusLine,
		err error,
	) {
		if _, err = c.cli.Run(probeCall(tool, cwd, "--version")); err != nil {
			return cliLine(tool, toolReport{}), err
		}
		_, err = c.cli.Run(probeCall(tool, cwd, "auth", "status"))
		return cliLine(tool, toolReport{installed: true, authed: err == nil}), err
	}
}

func unapproved(err error) bool {
	var failure problem.Error
	if !errors.As(err, &failure) {
		return false
	}
	return failure.Kind == problem.KindNeedsApproval || failure.Kind == problem.KindRefused
}

func probeCall(
	tool string,
	cwd string,
	args ...string,
) run.Call {
	call := run.NewCall(tool, cwd, args...)
	call.Timeout = probeTimeout
	return call
}
