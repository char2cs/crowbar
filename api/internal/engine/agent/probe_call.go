package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func probeCall(
	ctx context.Context,
	d *descriptor.Descriptor,
	endpoint spawn.ProbeEndpoint,
	method string,
	params map[string]any,
) (
	[]byte,
	error,
) {
	return protocol.CallOnce(ctx, d, protocol.Endpoint{
		Argv: endpoint.Argv,
		Env:  endpoint.Env,
		Run:  protocol.ConnectExec(endpoint.Run),
	}, method, params)
}
