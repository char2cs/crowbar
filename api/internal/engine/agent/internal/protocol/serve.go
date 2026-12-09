package protocol

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func StartAPIDriver(
	ctx context.Context,
	d *descriptor.Descriptor,
	stdio JSONRPCStdio,
	origin ApidriverOrigin,
) (
	*APIConn,
	error,
) {
	drv, err := StartApidriver(ctx, d, stdio, origin)
	if err != nil {
		return nil, err
	}
	return &APIConn{drv: drv}, nil
}

func StartServe(cmd *exec.Cmd) (
	JSONRPCStdio,
	error,
) {
	childIn, in, err := os.Pipe()
	if err != nil {
		return JSONRPCStdio{}, fmt.Errorf("protocol: serve stdin: %w", err)
	}
	out, childOut, err := os.Pipe()
	if err != nil {
		return JSONRPCStdio{}, errors.Join(fmt.Errorf("protocol: serve stdout: %w", err), childIn.Close(), in.Close())
	}
	cmd.Stdin, cmd.Stdout = childIn, childOut
	if err := cmd.Start(); err != nil {
		return JSONRPCStdio{}, errors.Join(
			fmt.Errorf("protocol: start serve: %w", err),
			childIn.Close(), childOut.Close(), in.Close(), out.Close(),
		)
	}
	if err := errors.Join(childIn.Close(), childOut.Close()); err != nil {
		return JSONRPCStdio{}, errors.Join(
			fmt.Errorf("protocol: serve pipes: %w", err),
			in.Close(), out.Close(), cmd.Process.Kill(), cmd.Wait(),
		)
	}
	return JSONRPCStdio{In: in, Out: out}, nil
}
