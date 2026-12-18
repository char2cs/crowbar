package inject

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/server"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/token"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	runnersRoute = "/v1/runners/"
	mcpRoute     = "/mcp/"
)

type Injector struct {
	set          serverSet
	listener     server.Listener
	relays       relay.RelayServers
	runnerTokens *token.Tokens
	relayTokens  *token.Tokens
	wires        server.Wires
	renderers    map[string]server.Renderer
}

func New(
	servers port.Servers,
	tools server.ToolSwitch,
	listener server.Listener,
	relays relay.RelayServers,
	wires server.Wires,
) (
	injector *Injector,
) {
	injector = &Injector{
		set:          serverSet{servers: servers, tools: tools},
		listener:     listener,
		relays:       relays,
		runnerTokens: token.NewTokens(),
		relayTokens:  token.NewTokens(),
		wires:        wires,
	}
	injector.renderers = map[string]server.Renderer{
		descriptor.WireKindJSONFile:    injector.jsonFile,
		descriptor.WireKindConfigFlags: injector.configFlags,
		descriptor.WireKindRelay:       injector.relay,
	}
	return injector
}

func (i *Injector) renderFor(
	ctx context.Context,
	providerID string,
) (
	render server.Renderer,
	wire descriptor.MCPWireSpec,
	err error,
) {
	found, err := i.wires.Get(ctx, providerID)
	if errors.Is(err, descriptor.ErrUnknown) {
		return nil, wire, spec.ErrUnsupported
	}
	if err != nil {
		return nil, wire, fmt.Errorf("mcpinject: descriptor: %w", err)
	}
	render, ok := i.renderers[found.MCPWire.Kind]
	if !ok {
		return nil, wire, spec.ErrUnsupported
	}
	return render, found.MCPWire, nil
}

func (i *Injector) Inject(
	ctx context.Context,
	req spec.Request,
) (
	injection spec.Injection,
	err error,
) {
	render, wire, err := i.renderFor(ctx, req.ProviderID)
	if err != nil {
		return spec.Injection{}, err
	}
	names, err := i.set.names(ctx, req.RunnerID, req.ProviderID)
	if err != nil || len(names) == 0 {
		return spec.Injection{}, err
	}
	return render(ctx, req, wire, names)
}

func (i *Injector) VerifyRunner(
	token string,
	server string,
) (
	runnerID string,
	err error,
) {
	return i.runnerTokens.Verify(token, server)
}

func (i *Injector) VerifyHook(
	token string,
	runnerID string,
) error {
	return i.runnerTokens.VerifyID(token, runnerID)
}

func (i *Injector) VerifyRelay(
	token string,
	server string,
) (
	relayID string,
	err error,
) {
	return i.relayTokens.Verify(token, server)
}

func (i *Injector) Release(
	runnerID string,
	tmpDir string,
	configFile string,
) error {
	i.runnerTokens.RevokeOwner(runnerID)
	i.relayTokens.RevokeOwner(runnerID)
	err := os.Remove(filepath.Join(tmpDir, configFile))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("mcpinject: release: %w", err)
	}
	return nil
}

func (i *Injector) runnerAccess(
	req spec.Request,
	names []string,
) (
	base string,
	token string,
	err error,
) {
	base, err = i.listener.URL()
	if err != nil {
		return "", "", fmt.Errorf("mcpinject: listener url: %w", err)
	}
	token, err = i.runnerTokens.Ensure(req.RunnerID, req.RunnerID, names)
	if err != nil {
		return "", "", err
	}
	return base, token, nil
}

func (i *Injector) MintRunnerToken(
	runnerID string,
) (
	token string,
	err error,
) {
	return i.runnerTokens.Issue(runnerID, runnerID, nil)
}

func (i *Injector) MintRelayToken(
	relayID string,
) (
	token string,
	err error,
) {
	return i.relayTokens.Issue(relayID, relayID, nil)
}

func serverURL(
	base string,
	runnerID string,
	server string,
) string {
	return strings.TrimRight(base, "/") + runnersRoute + runnerID + mcpRoute + server
}
