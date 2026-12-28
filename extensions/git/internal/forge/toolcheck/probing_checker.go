package toolcheck

import (
	"errors"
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
	sink FactSink
}

func NewChecker(
	exec run.Exec,
	sink FactSink,
) Checker {
	return probingChecker{cli: run.NewCLIRunner(exec), sink: sink}
}

func (c probingChecker) Publish(cwd string) {
	if cwd == "" {
		return
	}
	facts := []Fact{}
	for _, probe := range []func(string) (Fact, error){c.git, c.forgeCLI(run.ToolGH), c.forgeCLI(run.ToolGlab)} {
		fact, err := probe(cwd)
		if !unapproved(err) {
			facts = append(facts, fact)
		}
	}
	c.sink.Facts(factsTitle, facts)
}

func (c probingChecker) git(cwd string) (
	fact Fact,
	err error,
) {
	out, err := c.cli.Run(probeCall(run.ToolGit, cwd, "--version"))
	if err != nil {
		return gitFact(toolReport{}), err
	}
	return gitFact(toolReport{installed: true, version: versionNumber(out)}), nil
}

func (c probingChecker) forgeCLI(tool string) func(string) (Fact, error) {
	return func(cwd string) (
		fact Fact,
		err error,
	) {
		if _, err = c.cli.Run(probeCall(tool, cwd, "--version")); err != nil {
			return cliFact(tool, toolReport{}), err
		}
		_, err = c.cli.Run(probeCall(tool, cwd, "auth", "status"))
		return cliFact(tool, toolReport{installed: true, authed: err == nil}), err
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
