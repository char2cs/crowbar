package protocol

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func StartAPIDriver(
	ctx context.Context,
	d *descriptor.Descriptor,
	stdio jsonrpcconn.JSONRPCStdio,
	origin apiwire.ApidriverOrigin,
) (
	*APIConn,
	error,
) {
	drv, err := apiclient.StartApidriver(ctx, d, stdio, origin)
	if err != nil {
		return nil, err
	}
	return &APIConn{drv: drv}, nil
}

func StartServe(cmd *exec.Cmd) (
	jsonrpcconn.JSONRPCStdio,
	error,
) {
	childIn, in, err := os.Pipe()
	if err != nil {
		return jsonrpcconn.JSONRPCStdio{}, fmt.Errorf("protocol: serve stdin: %w", err)
	}
	out, childOut, err := os.Pipe()
	if err != nil {
		return jsonrpcconn.JSONRPCStdio{}, errors.Join(fmt.Errorf("protocol: serve stdout: %w", err), childIn.Close(), in.Close())
	}
	cmd.Stdin, cmd.Stdout = childIn, childOut
	if err := cmd.Start(); err != nil {
		return jsonrpcconn.JSONRPCStdio{}, errors.Join(
			fmt.Errorf("protocol: start serve: %w", err),
			childIn.Close(), childOut.Close(), in.Close(), out.Close(),
		)
	}
	if err := errors.Join(childIn.Close(), childOut.Close()); err != nil {
		return jsonrpcconn.JSONRPCStdio{}, errors.Join(
			fmt.Errorf("protocol: serve pipes: %w", err),
			in.Close(), out.Close(), cmd.Process.Kill(), cmd.Wait(),
		)
	}
	return jsonrpcconn.JSONRPCStdio{In: in, Out: out}, nil
}
