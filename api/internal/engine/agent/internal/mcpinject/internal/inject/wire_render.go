package inject

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"
)

const (
	jsonServersKey   = "mcpServers"
	bearerPrefix     = "Bearer "
	authorizationKey = "Authorization"
	millisPerSecond  = 1000
)

func (i *injecting) jsonFile(
	_ context.Context,
	req mcpspec.Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	injection mcpspec.Injection,
	err error,
) {
	base, credential, err := i.runnerAccess(req, names)
	if err != nil {
		return mcpspec.Injection{}, err
	}
	servers := make(map[string]mcpspec.JSON, len(names))
	allow := make([]string, 0, len(names))
	for _, name := range names {
		servers[name] = jsonEntry(wire, base, req.RunnerID, name, credential)
		allow = append(allow, wire.AllowPrefix+name+wire.AllowSuffix)
	}
	content, err := json.Marshal(map[string]any{jsonServersKey: servers})
	if err != nil {
		return mcpspec.Injection{}, fmt.Errorf("mcpinject: json config: %w", err)
	}
	path := filepath.Join(req.TmpDir, wire.File)
	if err = i.writeSecret(path, content); err != nil {
		return mcpspec.Injection{}, err
	}
	return mcpspec.Injection{Args: []string{wire.Flag, path}, Allow: allow}, nil
}

func jsonEntry(
	wire descriptor.MCPWireSpec,
	base string,
	runnerID string,
	name string,
	credential string,
) (
	entry mcpspec.JSON,
) {
	entry = mcpspec.JSON{
		Type:    wire.Transport,
		URL:     serverURL(base, runnerID, name),
		Headers: map[string]string{authorizationKey: bearerPrefix + credential},
	}
	if name == render.CoreServer {
		entry.AlwaysLoad = true
		return entry
	}
	entry.Timeout = wire.ToolTimeoutSec * millisPerSecond
	return entry
}

func (i *injecting) configFlags(
	_ context.Context,
	req mcpspec.Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	injection mcpspec.Injection,
	err error,
) {
	base, credential, err := i.runnerAccess(req, names)
	if err != nil {
		return mcpspec.Injection{}, err
	}
	var args []string
	for _, name := range names {
		args = append(args, serverFlags(wire, base, req.RunnerID, name)...)
	}
	for _, setting := range wire.Settings {
		args = append(args, wire.Flag, setting)
	}
	return mcpspec.Injection{Args: args, Env: []string{wire.TokenEnv + "=" + credential}}, nil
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
	if name == render.CoreServer {
		return args
	}
	return append(args, wire.Flag, prefix+"tool_timeout_sec="+strconv.Itoa(wire.ToolTimeoutSec))
}

const (
	relayMaxNames    = 16
	relayCommand     = "mcp"
	relayTokenSuffix = ".token"
)

func (i *injecting) relay(
	ctx context.Context,
	req mcpspec.Request,
	_ descriptor.MCPWireSpec,
	names []string,
) (
	injection mcpspec.Injection,
	err error,
) {
	names, err = i.relayNames(ctx, req.RelayID, names)
	if err != nil {
		return mcpspec.Injection{}, err
	}
	credential, err := i.relayTokens.Issue(req.RelayID, req.RunnerID, names)
	if err != nil {
		return mcpspec.Injection{}, err
	}
	tokenFile := filepath.Join(req.RelayDir, req.RelayID+relayTokenSuffix)
	if err = i.writeSecret(tokenFile, []byte(credential)); err != nil {
		return mcpspec.Injection{}, err
	}
	shims := make([]mcpspec.Shim, 0, len(names))
	for _, name := range names {
		shims = append(shims, relayShim(req, name, tokenFile))
	}
	return mcpspec.Injection{Servers: shims}, nil
}

func (i *injecting) relayNames(
	ctx context.Context,
	relayID string,
	computed []string,
) (
	names []string,
	err error,
) {
	stored, err := i.relayServers(ctx, relayID)
	if err != nil {
		return nil, fmt.Errorf("mcpinject: stored relay servers: %w", err)
	}
	if len(stored) > 0 {
		return stored, nil
	}
	names = computed[:min(len(computed), relayMaxNames)]
	if err = i.bindRelay(ctx, relayID, names); err != nil {
		return nil, fmt.Errorf("mcpinject: bind relay servers: %w", err)
	}
	return names, nil
}

func relayShim(
	req mcpspec.Request,
	name string,
	tokenFile string,
) mcpspec.Shim {
	return mcpspec.Shim{
		Name:    name,
		Command: req.CrowbarBin,
		Args: []string{
			relayCommand, "--relay", req.RelayID,
			"--server", name,
			"--token-file", tokenFile,
			"--host", req.DaemonHost,
		},
		Env: []mcpspec.ShimEnv{{Name: home.EnvVar, Value: req.CrowbarHome}},
	}
}
