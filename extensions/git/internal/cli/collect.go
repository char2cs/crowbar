package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
)

const (
	maxStdout = 8 << 20
	maxStderr = 1 << 20
)

func collect(
	req Request,
	child spawn.Child,
) (
	result Result,
	err error,
) {
	stdout, stderr := output.NewText(maxStdout), output.NewHead(maxStderr)
	err = output.Streams{Stdout: destination(req, stdout), Stderr: stderr}.Drain(child)
	if err != nil {
		child.Kill()
	}
	if errors.Is(err, output.ErrEnough) {
		return Result{}, nil
	}
	if err != nil {
		return Result{}, fmt.Errorf("cli: read %s: %w", req.Template, err)
	}
	exit, err := child.Wait()
	if err != nil {
		return Result{}, fmt.Errorf("cli: wait %s: %w", req.Template, err)
	}
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: int(exit)}, nil
}

func destination(
	req Request,
	collected io.Writer,
) io.Writer {
	if req.Stdout != nil {
		return req.Stdout
	}
	return collected
}
