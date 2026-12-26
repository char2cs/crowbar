package protocol

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func StartAPIDriver(
	ctx context.Context,
	d *descriptor.Descriptor,
	stdio connectref.Stdio,
	origin apiwire.Origin,
) (
	Conn,
	error,
) {
	return apiclient.Start(ctx, d, stdio, origin)
}

func StartServe(cmd *exec.Cmd) (
	connectref.Stdio,
	error,
) {
	childIn, in, err := os.Pipe()
	if err != nil {
		return connectref.Stdio{}, fmt.Errorf("protocol: serve stdin: %w", err)
	}
	out, childOut, err := os.Pipe()
	if err != nil {
		return connectref.Stdio{}, errors.Join(fmt.Errorf("protocol: serve stdout: %w", err), childIn.Close(), in.Close())
	}
	cmd.Stdin, cmd.Stdout = childIn, childOut
	if err := cmd.Start(); err != nil {
		return connectref.Stdio{}, errors.Join(
			fmt.Errorf("protocol: start serve: %w", err),
			childIn.Close(), childOut.Close(), in.Close(), out.Close(),
		)
	}
	if err := errors.Join(childIn.Close(), childOut.Close()); err != nil {
		return connectref.Stdio{}, errors.Join(
			fmt.Errorf("protocol: serve pipes: %w", err),
			in.Close(), out.Close(), cmd.Process.Kill(), cmd.Wait(),
		)
	}
	return connectref.Stdio{In: in, Out: out}, nil
}

func CallApidriverOnce(
	ctx context.Context,
	d *descriptor.Descriptor,
	dial apiwire.Dial,
	method string,
	params map[string]any,
) (
	json.RawMessage,
	error,
) {
	return apiclient.CallOnce(ctx, d, dial, method, params)
}
