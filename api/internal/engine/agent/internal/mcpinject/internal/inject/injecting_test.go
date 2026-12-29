package inject

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

type registryWires struct {
	registry descriptor.Registry
}

func (w registryWires) Get(
	ctx context.Context,
	providerID string,
) (
	*descriptor.Descriptor,
	error,
) {
	return w.registry.Get(ctx, providerID, nil)
}

func newWires() registryWires {
	return registryWires{registry: descriptor.New("")}
}

type fixedWires struct {
	found *descriptor.Descriptor
	err   error
}

func (w fixedWires) Get(
	_ context.Context,
	_ string,
) (
	*descriptor.Descriptor,
	error,
) {
	return w.found, w.err
}

type fakeServers struct {
	names []string
	err   error
}

func (f fakeServers) Names(
	_ context.Context,
	_ string,
) (
	[]string,
	error,
) {
	return f.names, f.err
}

type fakeSwitch struct {
	on  bool
	err error
}

func (f fakeSwitch) MCPEnabled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return f.on, f.err
}

type fakeListener struct {
	url string
	err error
}

func (f fakeListener) URL() (
	string,
	error,
) {
	return f.url, f.err
}

type fakeRelays struct {
	stored map[string][]string
	err    error
}

func (f *fakeRelays) Servers(
	_ context.Context,
	relayID string,
) (
	[]string,
	error,
) {
	return f.stored[relayID], f.err
}

func (f *fakeRelays) Bind(
	_ context.Context,
	relayID string,
	names []string,
) error {
	f.stored[relayID] = names
	return f.err
}

func (f *fakeRelays) Unbind(
	relayID string,
) {
	delete(f.stored, relayID)
}

type rig struct {
	injector Service
	relays   *fakeRelays
	request  mcpspec.Request
}

func newRig(
	t *testing.T,
	provider string,
	extensions []string,
) rig {
	t.Helper()
	home := t.TempDir()
	relays := &fakeRelays{stored: map[string][]string{}}
	injector := newInjector(
		fakeServers{names: extensions},
		fakeSwitch{on: true},
		fakeListener{url: "http://127.0.0.1:7000/"},
		relays,
		newWires(),
	)
	return rig{
		injector: injector,
		relays:   relays,
		request: mcpspec.Request{
			RunnerID:    "runner-1",
			ProviderID:  provider,
			TmpDir:      filepath.Join(home, "tmp"),
			RelayID:     "relay-1",
			RelayDir:    filepath.Join(home, "relay"),
			CrowbarBin:  "/bin/crowbar",
			CrowbarHome: home,
			DaemonHost:  "unix:///sock",
		},
	}
}

func TestInjectorInject(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name     string
		provider string
		injector Service
		err      error
	}{
		{
			name:     "unknown provider",
			provider: "other",
			injector: newInjector(fakeServers{}, fakeSwitch{on: true}, fakeListener{}, &fakeRelays{}, newWires()),
			err:      mcpspec.ErrUnsupported,
		},
		{
			name:     "tools off injects nothing",
			provider: "claude",
			injector: newInjector(fakeServers{names: []string{"crw_git"}}, fakeSwitch{}, fakeListener{}, &fakeRelays{}, newWires()),
		},
		{
			name:     "switch failure",
			provider: "claude",
			injector: newInjector(fakeServers{}, fakeSwitch{err: boom}, fakeListener{}, &fakeRelays{}, newWires()),
			err:      boom,
		},
		{
			name:     "servers failure",
			provider: "claude",
			injector: newInjector(fakeServers{err: boom}, fakeSwitch{on: true}, fakeListener{}, &fakeRelays{}, newWires()),
			err:      boom,
		},
		{
			name:     "listener failure",
			provider: "codex",
			injector: newInjector(fakeServers{}, fakeSwitch{on: true}, fakeListener{err: boom}, &fakeRelays{}, newWires()),
			err:      boom,
		},
		{
			name:     "descriptor without an mcp wire injects nothing",
			provider: "claude",
			injector: newInjector(fakeServers{err: boom}, fakeSwitch{on: true}, fakeListener{err: boom}, &fakeRelays{}, fixedWires{found: &descriptor.Descriptor{}}),
		},
		{
			name:     "descriptor with a wire nothing renders",
			provider: "claude",
			injector: newInjector(fakeServers{}, fakeSwitch{on: true}, fakeListener{}, &fakeRelays{}, fixedWires{found: &descriptor.Descriptor{MCPWire: descriptor.MCPWireSpec{Kind: "tarball"}}}),
			err:      mcpspec.ErrUnsupported,
		},
		{
			name:     "descriptor lookup failure",
			provider: "claude",
			injector: newInjector(fakeServers{}, fakeSwitch{on: true}, fakeListener{}, &fakeRelays{}, fixedWires{err: boom}),
			err:      boom,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := newRig(t, tc.provider, nil).request
			got, err := tc.injector.Inject(context.Background(), request)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, mcpspec.Injection{}, got)
		})
	}
}

func TestInjectorRunnerTokens(t *testing.T) {
	r := newRig(t, "codex", []string{"crw_git"})
	got, err := r.injector.Inject(context.Background(), r.request)
	require.NoError(t, err)
	token := strings.TrimPrefix(got.Env[0], "CROWBAR_RUNNER_TOKEN"+"=")

	id, err := r.injector.VerifyRunner(token, "crw_git")
	require.NoError(t, err)
	require.Equal(t, "runner-1", id)

	_, err = r.injector.VerifyRunner(token, "crw_other")
	require.ErrorIs(t, err, mcpspec.ErrNotFound)

	_, err = r.injector.VerifyRelay(token, "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)

	require.NoError(t, r.injector.Release("runner-1", r.request.TmpDir, "mcp.json"))
	_, err = r.injector.VerifyRunner(token, "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
}

func TestInjectorReleaseRemovesConfigAndRelayToken(t *testing.T) {
	r := newRig(t, "claude", nil)
	_, err := r.injector.Inject(context.Background(), r.request)
	require.NoError(t, err)
	config := filepath.Join(r.request.TmpDir, "mcp.json")
	require.FileExists(t, config)

	hermes := r.request
	hermes.ProviderID = "hermes"
	_, err = r.injector.Inject(context.Background(), hermes)
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(hermes.RelayDir, hermes.RelayID+relayTokenSuffix))
	require.NoError(t, err)
	_, err = r.injector.VerifyRelay(string(raw), "crw")
	require.NoError(t, err)

	require.NoError(t, r.injector.Release(r.request.RunnerID, r.request.TmpDir, "mcp.json"))
	require.NoFileExists(t, config)
	_, err = r.injector.VerifyRelay(string(raw), "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
	require.NoError(t, r.injector.Release(r.request.RunnerID, r.request.TmpDir, "mcp.json"))
}

func TestInjectorMintRunnerToken(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		servers  []string
	}{
		{name: "claude keeps the minted token", provider: "claude", servers: []string{"crw_ext"}},
		{name: "codex keeps the minted token", provider: "codex", servers: []string{"crw_ext"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.provider, tc.servers)
			minted, err := r.injector.MintRunnerToken(r.request.RunnerID)
			require.NoError(t, err)

			_, err = r.injector.VerifyRunner(minted, "crw")
			require.ErrorIs(t, err, mcpspec.ErrNotFound)

			_, err = r.injector.Inject(context.Background(), r.request)
			require.NoError(t, err)

			requireRunnerServers(t, r, minted, append([]string{"crw"}, tc.servers...))
		})
	}
}

func TestInjectorVerifyHook(t *testing.T) {
	r := newRig(t, "claude", nil)
	minted, err := r.injector.MintRunnerToken("runner-1")
	require.NoError(t, err)
	other, err := r.injector.MintRunnerToken("runner-2")
	require.NoError(t, err)

	cases := []struct {
		name  string
		token string
		id    string
		err   error
	}{
		{name: "token of the runner", token: minted, id: "runner-1"},
		{name: "token of another runner", token: other, id: "runner-1", err: mcpspec.ErrUnauthorized},
		{name: "malformed", token: "bad", id: "runner-1", err: mcpspec.ErrUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, r.injector.VerifyHook(tc.token, tc.id), tc.err)
		})
	}
}

func TestInjectorMintRunnerTokenIsRevokedWithTheRunner(t *testing.T) {
	r := newRig(t, "claude", nil)
	minted, err := r.injector.MintRunnerToken(r.request.RunnerID)
	require.NoError(t, err)

	require.NoError(t, r.injector.Release(r.request.RunnerID, r.request.TmpDir, "mcp.json"))

	_, err = r.injector.VerifyRunner(minted, "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
}

func TestInjectorMintRelayTokenOpensNoServerUntilInjected(t *testing.T) {
	r := newRig(t, "hermes", []string{"crw_ext"})

	minted, err := r.injector.MintRelayToken("relay-1", "runner-1")
	require.NoError(t, err)

	relayID, err := r.injector.VerifyRelay(minted, "crw")
	require.ErrorIs(t, err, mcpspec.ErrNotFound)
	require.Empty(t, relayID)
	_, err = r.injector.VerifyRelay("relay-1.forged", "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
}

func requireRunnerServers(
	t *testing.T,
	r rig,
	token string,
	servers []string,
) {
	t.Helper()
	for _, server := range servers {
		id, err := r.injector.VerifyRunner(token, server)
		require.NoError(t, err)
		require.Equal(t, r.request.RunnerID, id)
	}
}

func newInjector(
	servers env.Servers,
	tools fakeSwitch,
	listener fakeListener,
	relays *fakeRelays,
	wires interface {
		Get(ctx context.Context, providerID string) (*descriptor.Descriptor, error)
	},
) Service {
	return New(servers, tools.MCPEnabled, listener.URL, relays.Servers, relays.Bind, relays.Unbind, writeSecretFile, wires.Get)
}

func writeSecretFile(
	path string,
	content []byte,
) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o600)
}

func TestInjectorRetireKeepsOnlyRecentRunnersCredentials(t *testing.T) {
	r := newRig(t, "hermes", []string{"crw_ext"})
	runners := make([]string, 0, 300)
	relays := make([]string, 0, 300)
	for i := range 300 {
		runnerID := fmt.Sprintf("runner-%d", i)
		runner, err := r.injector.MintRunnerToken(runnerID)
		require.NoError(t, err)
		relay, err := r.injector.MintRelayToken(fmt.Sprintf("relay-%d", i), runnerID)
		require.NoError(t, err)
		r.injector.Retire(runnerID)
		runners, relays = append(runners, runner), append(relays, relay)
	}

	require.ErrorIs(t, r.injector.VerifyHook(runners[0], "runner-0"), mcpspec.ErrUnauthorized)
	require.NoError(t, r.injector.VerifyHook(runners[299], "runner-299"))
	_, err := r.injector.VerifyRelay(relays[0], "crowbar")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
	_, err = r.injector.VerifyRelay(relays[299], "crowbar")
	require.ErrorIs(t, err, mcpspec.ErrNotFound)
}

func TestInjectorUnbindForgetsWhatARelayWasBoundTo(t *testing.T) {
	r := newRig(t, "hermes", []string{"crw_ext"})
	_, err := r.injector.Inject(t.Context(), r.request)
	require.NoError(t, err)
	require.Contains(t, r.relays.stored, r.request.RelayID)

	r.injector.Unbind(r.request.RelayID)

	require.Empty(t, r.relays.stored)
}

func TestInjectorGivesAnAgentNoMoreServersThanItsDescriptorTakes(t *testing.T) {
	extensions := make([]string, 0, 20)
	for i := range 20 {
		extensions = append(extensions, fmt.Sprintf("crw_x%02d", i))
	}
	every := append([]string{"crw"}, extensions...)
	added := fixedWires{found: &descriptor.Descriptor{MCPWire: descriptor.MCPWireSpec{Kind: descriptor.WireKindRelay, MaxServers: new(3)}}}
	unlimited := fixedWires{found: &descriptor.Descriptor{MCPWire: descriptor.MCPWireSpec{Kind: descriptor.WireKindRelay}}}
	roomy := fixedWires{found: &descriptor.Descriptor{MCPWire: descriptor.MCPWireSpec{Kind: descriptor.WireKindRelay, MaxServers: new(50)}}}
	cases := []struct {
		name  string
		wires interface {
			Get(ctx context.Context, providerID string) (*descriptor.Descriptor, error)
		}
		want []string
	}{
		{name: "hermes", wires: newWires(), want: every[:16]},
		{name: "added", wires: added, want: []string{"crw", "crw_x00", "crw_x01"}},
		{name: "roomy", wires: roomy, want: every},
		{name: "unlimited", wires: unlimited, want: every},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.name, nil)
			injector := newInjector(fakeServers{names: extensions}, fakeSwitch{on: true}, fakeListener{}, r.relays, tc.wires)

			_, err := injector.Inject(t.Context(), r.request)

			require.NoError(t, err)
			require.Equal(t, tc.want, r.relays.stored[r.request.RelayID])
		})
	}
}
