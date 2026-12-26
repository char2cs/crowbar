package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"

	"github.com/char2cs/crowbar/api/tests/extkit/session/command"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

type CLI struct {
	binary string
	home   config.Home
}

func New(
	binary string,
	homeDir config.Home,
) CLI {
	return CLI{binary: binary, home: homeDir}
}

func (c CLI) Run(
	ctx context.Context,
	args ...string,
) (
	result Result,
	err error,
) {
	var stdout, stderr bytes.Buffer
	cmd := &exec.Cmd{
		Path:   c.binary,
		Args:   append([]string{c.binary}, args...),
		Dir:    c.home.Root,
		Env:    c.home.Env(nil),
		Stdout: &stdout,
		Stderr: &stderr,
	}
	runErr := command.Execute(ctx, cmd)
	var exit *exec.ExitError
	stopped := ctx.Err() != nil
	failedToRun := runErr != nil && !errors.As(runErr, &exit)
	if stopped || failedToRun {
		return Result{}, fmt.Errorf("run %v: %w", args, errors.Join(ctx.Err(), runErr))
	}
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), Code: cmd.ProcessState.ExitCode()}, nil
}
