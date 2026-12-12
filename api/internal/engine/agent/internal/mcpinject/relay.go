package mcpinject

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	relayMaxNames    = 16
	relayCommand     = "mcp"
	relayTokenSuffix = ".token"
)

func (i *Injector) relay(
	ctx context.Context,
	req Request,
	_ descriptor.MCPWireSpec,
	names []string,
) (
	injection Injection,
	err error,
) {
	names, err = i.relayNames(ctx, req.RelayID, names)
	if err != nil {
		return Injection{}, err
	}
	token, err := i.relayTokens.Issue(req.RelayID, req.RunnerID, names)
	if err != nil {
		return Injection{}, err
	}
	tokenFile := filepath.Join(req.RelayDir, req.RelayID+relayTokenSuffix)
	if err = writeSecret(tokenFile, []byte(token)); err != nil {
		return Injection{}, err
	}
	shims := make([]Shim, 0, len(names))
	for _, name := range names {
		shims = append(shims, relayShim(req, name, tokenFile))
	}
	return Injection{Servers: shims}, nil
}

func (i *Injector) relayNames(
	ctx context.Context,
	relayID string,
	computed []string,
) (
	names []string,
	err error,
) {
	stored, err := i.relays.Servers(ctx, relayID)
	if err != nil {
		return nil, fmt.Errorf("mcpinject: stored relay servers: %w", err)
	}
	if len(stored) > 0 {
		return stored, nil
	}
	names = computed[:min(len(computed), relayMaxNames)]
	if err = i.relays.Bind(ctx, relayID, names); err != nil {
		return nil, fmt.Errorf("mcpinject: bind relay servers: %w", err)
	}
	return names, nil
}

func relayShim(
	req Request,
	name string,
	tokenFile string,
) Shim {
	return Shim{
		Name:    name,
		Command: req.CrowbarBin,
		Args: []string{
			relayCommand, "--relay", req.RelayID,
			"--server", name,
			"--token-file", tokenFile,
			"--host", req.DaemonHost,
		},
		Env: []ShimEnv{{Name: home.EnvVar, Value: req.CrowbarHome}},
	}
}
