package mount

import (
	"context"
	"os/exec"
)

type CommandFunc func(ctx context.Context, args ...string) ([]byte, error)

func RunMount(
	ctx context.Context,
	args ...string,
) (
	output []byte,
	err error,
) {
	cmd := exec.CommandContext(ctx, mountCommand)
	cmd.Args = append(cmd.Args, args...)
	return cmd.CombinedOutput()
}

func RunUnmount(
	ctx context.Context,
	args ...string,
) (
	output []byte,
	err error,
) {
	cmd := exec.CommandContext(ctx, unmountCommand)
	cmd.Args = append(cmd.Args, args...)
	return cmd.CombinedOutput()
}

func RunImage(
	ctx context.Context,
	args ...string,
) (
	output []byte,
	err error,
) {
	cmd := exec.CommandContext(ctx, imageCommand)
	cmd.Args = append(cmd.Args, args...)
	return cmd.CombinedOutput()
}
