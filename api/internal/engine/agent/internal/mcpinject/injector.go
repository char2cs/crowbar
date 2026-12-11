package mcpinject

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	runnersRoute = "/v1/runners/"
	mcpRoute     = "/mcp/"
)

type Injector struct {
	set          serverSet
	listener     Listener
	relays       RelayServers
	runnerTokens *Tokens
	relayTokens  *Tokens
	wires        Wires
	renderers    map[string]renderer
}

func New(
	servers port.Servers,
	tools ToolSwitch,
	listener Listener,
	relays RelayServers,
	wires Wires,
) (
	injector *Injector,
) {
	injector = &Injector{
		set:          serverSet{servers: servers, tools: tools},
		listener:     listener,
		relays:       relays,
		runnerTokens: NewTokens(),
		relayTokens:  NewTokens(),
		wires:        wires,
	}
	injector.renderers = map[string]renderer{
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
	render renderer,
	wire descriptor.MCPWireSpec,
	err error,
) {
	found, err := i.wires.Get(ctx, providerID)
	if errors.Is(err, descriptor.ErrUnknown) {
		return nil, wire, ErrUnsupported
	}
	if err != nil {
		return nil, wire, fmt.Errorf("mcpinject: descriptor: %w", err)
	}
	render, ok := i.renderers[found.MCPWire.Kind]
	if !ok {
		return nil, wire, ErrUnsupported
	}
	return render, found.MCPWire, nil
}

func (i *Injector) Inject(
	ctx context.Context,
	req Request,
) (
	injection Injection,
	err error,
) {
	render, wire, err := i.renderFor(ctx, req.ProviderID)
	if err != nil {
		return Injection{}, err
	}
	names, err := i.set.names(ctx, req.RunnerID, req.ProviderID)
	if err != nil || len(names) == 0 {
		return Injection{}, err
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
	req Request,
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
