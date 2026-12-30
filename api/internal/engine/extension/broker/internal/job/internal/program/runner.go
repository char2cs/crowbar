package program

import (
	"context"
	"os/exec"
)

type Runner interface {
	Run(ctx context.Context, command *exec.Cmd, streams Streams) (exit Exit, err error)
}
