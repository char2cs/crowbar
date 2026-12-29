package inject

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject/token"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

const (
	runnersRoute = "/v1/runners/"
	mcpRoute     = "/mcp/"
)

type injecting struct {
	servers      env.Servers
	mcpEnabled   func(ctx context.Context, providerID string) (bool, error)
	listenerURL  func() (string, error)
	relayServers func(ctx context.Context, relayID string) ([]string, error)
	bindRelay    func(ctx context.Context, relayID string, names []string) error
	unbindRelay  func(relayID string)
	writeSecret  func(path string, content []byte) error
	runnerTokens token.Store
	relayTokens  token.Store
	wires        func(ctx context.Context, providerID string) (*descriptor.Descriptor, error)
	renderers    map[string]render.Wire
}

func New(
	servers env.Servers,
	mcpEnabled func(ctx context.Context, providerID string) (bool, error),
	listenerURL func() (string, error),
	relayServers func(ctx context.Context, relayID string) ([]string, error),
	bindRelay func(ctx context.Context, relayID string, names []string) error,
	unbindRelay func(relayID string),
	writeSecret func(path string, content []byte) error,
	wires func(ctx context.Context, providerID string) (*descriptor.Descriptor, error),
) Service {
	injector := &injecting{
		servers:      servers,
		mcpEnabled:   mcpEnabled,
		listenerURL:  listenerURL,
		relayServers: relayServers,
		bindRelay:    bindRelay,
		unbindRelay:  unbindRelay,
		writeSecret:  writeSecret,
		runnerTokens: token.NewStore(),
		relayTokens:  token.NewStore(),
		wires:        wires,
	}
	injector.renderers = map[string]render.Wire{
		descriptor.WireKindJSONFile:    injector.jsonFile,
		descriptor.WireKindConfigFlags: injector.configFlags,
		descriptor.WireKindRelay:       injector.relay,
	}
	return Service{Verifier: injector, Minter: injector, Applier: injector}
}

func (i *injecting) renderFor(
	ctx context.Context,
	providerID string,
) (
	renderer render.Wire,
	wire descriptor.MCPWireSpec,
	err error,
) {
	found, err := i.wires(ctx, providerID)
	if errors.Is(err, descriptor.ErrUnknown) {
		return nil, wire, mcpspec.ErrUnsupported
	}
	if err != nil {
		return nil, wire, fmt.Errorf("mcpinject: descriptor: %w", err)
	}
	if found.MCPWire.Kind == "" {
		return nil, wire, nil
	}
	renderer, ok := i.renderers[found.MCPWire.Kind]
	if !ok {
		return nil, wire, mcpspec.ErrUnsupported
	}
	return renderer, found.MCPWire, nil
}

func (i *injecting) Inject(
	ctx context.Context,
	req mcpspec.Request,
) (
	injection mcpspec.Injection,
	err error,
) {
	renderer, wire, err := i.renderFor(ctx, req.ProviderID)
	if err != nil || renderer == nil {
		return mcpspec.Injection{}, err
	}
	names, err := render.ServerNames(ctx, i.servers, i.mcpEnabled, req.RunnerID, req.ProviderID)
	if err != nil || len(names) == 0 {
		return mcpspec.Injection{}, err
	}
	if limit := wire.ServerLimit(); limit > 0 {
		names = names[:min(limit, len(names))]
	}
	return renderer(ctx, req, wire, names)
}

func (i *injecting) VerifyRunner(
	credential string,
	serverName string,
) (
	runnerID string,
	err error,
) {
	return i.runnerTokens.Verify(credential, serverName)
}

func (i *injecting) VerifyHook(
	credential string,
	runnerID string,
) error {
	return i.runnerTokens.VerifyID(credential, runnerID)
}

func (i *injecting) VerifyRelay(
	credential string,
	serverName string,
) (
	relayID string,
	err error,
) {
	return i.relayTokens.Verify(credential, serverName)
}

func (i *injecting) Retire(
	runnerID string,
) (
	relayIDs []string,
) {
	i.runnerTokens.Retire(runnerID)
	return i.relayTokens.Retire(runnerID)
}

func (i *injecting) Unbind(
	relayID string,
) {
	i.unbindRelay(relayID)
}

func (i *injecting) Release(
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

func (i *injecting) runnerAccess(
	req mcpspec.Request,
	names []string,
) (
	base string,
	credential string,
	err error,
) {
	base, err = i.listenerURL()
	if err != nil {
		return "", "", fmt.Errorf("mcpinject: listener url: %w", err)
	}
	credential, err = i.runnerTokens.Ensure(req.RunnerID, req.RunnerID, names)
	if err != nil {
		return "", "", err
	}
	return base, credential, nil
}

func (i *injecting) MintRunnerToken(
	runnerID string,
) (
	credential string,
	err error,
) {
	return i.runnerTokens.Issue(runnerID, runnerID, nil)
}

func (i *injecting) MintRelayToken(
	relayID string,
	runnerID string,
) (
	credential string,
	err error,
) {
	return i.relayTokens.Issue(relayID, runnerID, nil)
}

func serverURL(
	base string,
	runnerID string,
	serverName string,
) string {
	return strings.TrimRight(base, "/") + runnersRoute + runnerID + mcpRoute + serverName
}
