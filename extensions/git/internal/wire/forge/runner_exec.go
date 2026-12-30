package forge

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire"
)

type runnerExec struct {
	runner wiregit.Runner
}

func (e runnerExec) Run(call run.Call) (
	out run.Output,
	err error,
) {
	result, err := e.runner.Run(cli.Request{
		Template: call.Tool,
		Cwd:      call.Cwd,
		Args:     call.Args,
		Stdin:    call.Stdin,
		Timeout:  call.Timeout,
	})
	if err != nil {
		return run.Output{}, fmt.Errorf("forge: run %s: %w", call.Tool, err)
	}
	return run.Output{Stdout: result.Stdout, Stderr: result.Stderr, ExitCode: result.ExitCode}, nil
}
