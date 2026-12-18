package inject

import (
	"context"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func (i *Injector) configFlags(
	_ context.Context,
	req spec.Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	injection spec.Injection,
	err error,
) {
	base, token, err := i.runnerAccess(req, names)
	if err != nil {
		return spec.Injection{}, err
	}
	var args []string
	for _, name := range names {
		args = append(args, serverFlags(wire, base, req.RunnerID, name)...)
	}
	for _, setting := range wire.Settings {
		args = append(args, wire.Flag, setting)
	}
	return spec.Injection{Args: args, Env: []string{wire.TokenEnv + "=" + token}}, nil
}

func serverFlags(
	wire descriptor.MCPWireSpec,
	base string,
	runnerID string,
	name string,
) []string {
	prefix := wire.Table + "." + name + "."
	args := []string{
		wire.Flag, prefix + "url=" + strconv.Quote(serverURL(base, runnerID, name)),
		wire.Flag, prefix + "bearer_token_env_var=" + strconv.Quote(wire.TokenEnv),
		wire.Flag, prefix + "default_tools_approval_mode=" + strconv.Quote(wire.ApprovalMode),
	}
	if name == coreServer {
		return args
	}
	return append(args, wire.Flag, prefix+"tool_timeout_sec="+strconv.Itoa(wire.ToolTimeoutSec))
}
