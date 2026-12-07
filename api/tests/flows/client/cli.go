package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type CLI struct {
	Binary string
	Dir    string
	Env    []string
}

func (c CLI) Run(
	ctx context.Context,
	stdin string,
	args ...string,
) (
	result CLIResult,
	err error,
) {
	var stdout, stderr bytes.Buffer
	cmd := &exec.Cmd{
		Path:   c.Binary,
		Args:   append([]string{c.Binary}, args...),
		Dir:    c.Dir,
		Stdin:  strings.NewReader(stdin),
		Env:    c.Env,
		Stdout: &stdout,
		Stderr: &stderr,
	}
	if err = cmd.Start(); err != nil {
		return result, fmt.Errorf("run %s: %w", c.Binary, err)
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	select {
	case err = <-waited:
	case <-ctx.Done():
		err = errors.Join(ctx.Err(), cmd.Process.Kill(), <-waited)
	}
	result = CLIResult{Stdout: stdout.String(), Stderr: stderr.String(), Exit: cmd.ProcessState.ExitCode()}
	var exited *exec.ExitError
	if err != nil && !errors.As(err, &exited) {
		return result, fmt.Errorf("run %s: %w", c.Binary, err)
	}
	if ctx.Err() != nil {
		return result, fmt.Errorf("run %s: %w", c.Binary, ctx.Err())
	}
	return result, nil
}
