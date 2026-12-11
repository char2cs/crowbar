package mcpinject

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	providerClaude = "claude"
	providerCodex  = "codex"
	providerHermes = "hermes"
	runnersRoute   = "/v1/runners/"
	mcpRoute       = "/mcp/"
)

type Injector struct {
	set          serverSet
	listener     Listener
	relays       RelayServers
	runnerTokens *Tokens
	relayTokens  *Tokens
	renderers    map[string]renderer
}

func New(
	servers port.Servers,
	tools ToolSwitch,
	listener Listener,
	relays RelayServers,
) (
	injector *Injector,
) {
	injector = &Injector{
		set:          serverSet{servers: servers, tools: tools},
		listener:     listener,
		relays:       relays,
		runnerTokens: NewTokens(),
		relayTokens:  NewTokens(),
	}
	injector.renderers = map[string]renderer{
		providerClaude: injector.withoutContext(injector.claude),
		providerCodex:  injector.withoutContext(injector.codex),
		providerHermes: injector.hermes,
	}
	return injector
}

func (i *Injector) withoutContext(
	render func(Request, []string) (Injection, error),
) renderer {
	return func(
		_ context.Context,
		req Request,
		names []string,
	) (
		Injection,
		error,
	) {
		return render(req, names)
	}
}

func (i *Injector) Inject(
	ctx context.Context,
	req Request,
) (
	injection Injection,
	err error,
) {
	render, ok := i.renderers[req.ProviderID]
	if !ok {
		return Injection{}, ErrUnsupported
	}
	names, err := i.set.names(ctx, req.RunnerID, req.ProviderID)
	if err != nil || len(names) == 0 {
		return Injection{}, err
	}
	return render(ctx, req, names)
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
) error {
	i.runnerTokens.RevokeOwner(runnerID)
	i.relayTokens.RevokeOwner(runnerID)
	err := os.Remove(filepath.Join(tmpDir, claudeConfigFile))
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
