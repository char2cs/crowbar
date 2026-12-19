package transport

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"slices"
)

type Spawn func(
	ctx context.Context,
) (io.ReadWriteCloser, error)

func Command(
	command string,
	args []string,
	dir string,
	onExit func(),
) Spawn {
	return func(
		_ context.Context,
	) (
		io.ReadWriteCloser,
		error,
	) {
		path, err := exec.LookPath(command)
		if err != nil {
			return nil, fmt.Errorf("process: lookup %s: %w", command, err)
		}
		cmd := &exec.Cmd{
			Path: path,
			Args: slices.Concat([]string{command}, args),
			Dir:  dir,
		}
		return New(cmd, onExit)
	}
}
