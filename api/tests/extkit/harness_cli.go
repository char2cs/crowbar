package extkit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
)

type HarnessCLI struct {
	binary string
	home   HarnessHome
}

func NewHarnessCLI(
	binary string,
	home HarnessHome,
) HarnessCLI {
	return HarnessCLI{binary: binary, home: home}
}

func (c HarnessCLI) Run(
	ctx context.Context,
	args ...string,
) (
	result HarnessCLIResult,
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
	runErr := execute(ctx, cmd)
	var exit *exec.ExitError
	stopped := ctx.Err() != nil
	failedToRun := runErr != nil && !errors.As(runErr, &exit)
	if stopped || failedToRun {
		return HarnessCLIResult{}, fmt.Errorf("run %v: %w", args, errors.Join(ctx.Err(), runErr))
	}
	return HarnessCLIResult{Stdout: stdout.String(), Stderr: stderr.String(), Code: cmd.ProcessState.ExitCode()}, nil
}
