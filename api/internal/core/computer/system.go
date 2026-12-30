package computer

import (
	"context"
	"os"
	"os/exec"
	"runtime"
)

func System(
	ctx context.Context,
) string {
	return Name(ctx, runtime.GOOS, output, os.Hostname)
}

func output(
	ctx context.Context,
	command ...string,
) (
	out []byte,
	err error,
) {
	return exec.CommandContext(ctx, command[0], command[1:]...).Output()
}
