package forge

import (
	"strings"
	"time"
)

const (
	probeTimeout     = 5 * time.Second
	gitVersionPrefix = "git version "
)

type Checker struct {
	cli  *cliRunner
	sink StatusSink
}

func NewChecker(
	exec Exec,
	sink StatusSink,
) *Checker {
	return &Checker{cli: newCLIRunner(exec), sink: sink}
}

func (c *Checker) Publish(cwd string) {
	c.sink.Status([]StatusLine{
		gitLine(c.probeGit(cwd)),
		cliLine(toolGH, c.probeCLI(toolGH, cwd)),
		cliLine(toolGlab, c.probeCLI(toolGlab, cwd)),
	})
}

func (c *Checker) probeGit(cwd string) toolReport {
	out, err := c.cli.run(probeCall(toolGit, cwd, "--version"))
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
	if _, err := c.cli.run(probeCall(tool, cwd, "--version")); err != nil {
		return toolReport{}
	}
	_, err := c.cli.run(probeCall(tool, cwd, "auth", "status"))
	return toolReport{installed: true, authed: err == nil}
}

func probeCall(
	tool string,
	cwd string,
	args ...string,
) Call {
	call := newCall(tool, cwd, args...)
	call.Timeout = probeTimeout
	return call
}
