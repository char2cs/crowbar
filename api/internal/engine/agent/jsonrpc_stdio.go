package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func jsonrpcStdio(
	process port.Process,
) protocol.JSONRPCStdio {
	return protocol.JSONRPCStdio{In: deadlineInput{process.Stdin()}, Out: process.Stdout()}
}
