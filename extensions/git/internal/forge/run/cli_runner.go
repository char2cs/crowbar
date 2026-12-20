package run

import (
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
)

const callTimeout = 30 * time.Second

type cliRunner struct {
	exec Exec
}

func NewCLIRunner(exec Exec) *cliRunner {
	return &cliRunner{exec: exec}
}

func NewCall(
	tool string,
	cwd string,
	args ...string,
) Call {
	return Call{Tool: tool, Cwd: cwd, Args: args, Timeout: callTimeout}
}

func (c *cliRunner) Run(call Call) (
	stdout string,
	err error,
) {
	out, err := c.exec.Run(call)
	if err != nil {
		return "", &fault.CLIError{Tool: call.Tool, Verb: verbOf(call), Err: err}
	}
	if out.ExitCode != 0 {
		return "", &fault.CLIError{
			Tool:   call.Tool,
			Verb:   verbOf(call),
			Stderr: strings.TrimSpace(out.Stderr),
			Err:    &fault.ExitError{Code: out.ExitCode},
		}
	}
	return out.Stdout, nil
}

func verbOf(call Call) string {
	if len(call.Args) == 0 {
		return ""
	}
	return call.Args[0]
}
