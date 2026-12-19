package check

import (
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

const (
	probeTimeout     = 5 * time.Second
	gitVersionPrefix = "git version "
)

type Checker struct {
	cli  *run.CliRunner
	sink StatusSink
}

func NewChecker(
	exec run.Exec,
	sink StatusSink,
) *Checker {
	return &Checker{cli: run.NewCLIRunner(exec), sink: sink}
}

func (c *Checker) Publish(cwd string) {
	c.sink.Status([]StatusLine{
		gitLine(c.probeGit(cwd)),
		cliLine(run.ToolGH, c.probeCLI(run.ToolGH, cwd)),
		cliLine(run.ToolGlab, c.probeCLI(run.ToolGlab, cwd)),
	})
}

func (c *Checker) probeGit(cwd string) toolReport {
	out, err := c.cli.Run(probeCall(run.ToolGit, cwd, "--version"))
	if err != nil {
		return toolReport{}
	}
	version := strings.TrimPrefix(strings.TrimSpace(out), gitVersionPrefix)
	return toolReport{installed: true, version: version}
}

func (c *Checker) probeCLI(
	tool string,
	cwd string,
) toolReport {
	if _, err := c.cli.Run(probeCall(tool, cwd, "--version")); err != nil {
		return toolReport{}
	}
	_, err := c.cli.Run(probeCall(tool, cwd, "auth", "status"))
	return toolReport{installed: true, authed: err == nil}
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
