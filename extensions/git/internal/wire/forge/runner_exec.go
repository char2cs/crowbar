package forge

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type runnerExec struct {
	runner wiregit.Runner
}

func (e runnerExec) Run(call forge.Call) (
	out forge.Output,
	err error,
) {
	result, err := e.runner.Run(cli.Request{
		Template: call.Tool,
		Cwd:      call.Cwd,
		Args:     call.Args,
		Timeout:  call.Timeout,
	})
	if err != nil {
		return forge.Output{}, fmt.Errorf("forge: run %s: %w", call.Tool, err)
	}
	return forge.Output{Stdout: result.Stdout, Stderr: result.Stderr, ExitCode: result.ExitCode}, nil
}
