package extkit

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

type HarnessRun func(
	ctx context.Context,
	dir string,
	name string,
	args ...string,
) error

func ExecRun(
	ctx context.Context,
	dir string,
	name string,
	args ...string,
) error {
	var output bytes.Buffer
	cmd := &exec.Cmd{
		Path:   name,
		Args:   append([]string{name}, args...),
		Dir:    dir,
		Stdout: &output,
		Stderr: &output,
	}
	if path, err := exec.LookPath(name); err == nil {
		cmd.Path = path
	}
	if err := execute(ctx, cmd); err != nil {
		return fmt.Errorf("%s %v: %w: %s", name, args, err, output.String())
	}
	return nil
}
