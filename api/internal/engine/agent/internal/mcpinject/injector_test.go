package mcpinject

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeServers struct {
	names []string
	err   error
}

func (f fakeServers) Names(
	_ context.Context,
	_ string,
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

type rig struct {
	injector *Injector
	relays   *fakeRelays
	request  Request
}

func newRig(
	t *testing.T,
	provider string,
	extensions []string,
) rig {
	t.Helper()
	home := t.TempDir()
	relays := &fakeRelays{stored: map[string][]string{}}
	injector := New(
		fakeServers{names: extensions},
		fakeSwitch{on: true},
		fakeListener{url: "http://127.0.0.1:7000/"},
		relays,
	)
	return rig{
		injector: injector,
		relays:   relays,
		request: Request{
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
		injector *Injector
		err      error
	}{
		{
			name:     "unknown provider",
			provider: "other",
			injector: New(fakeServers{}, fakeSwitch{on: true}, fakeListener{}, &fakeRelays{}),
			err:      ErrUnsupported,
		},
		{
			name:     "tools off injects nothing",
			provider: providerClaude,
			injector: New(fakeServers{names: []string{"crw_git"}}, fakeSwitch{}, fakeListener{}, &fakeRelays{}),
		},
		{
			name:     "switch failure",
			provider: providerClaude,
			injector: New(fakeServers{}, fakeSwitch{err: boom}, fakeListener{}, &fakeRelays{}),
			err:      boom,
		},
		{
			name:     "servers failure",
			provider: providerClaude,
			injector: New(fakeServers{err: boom}, fakeSwitch{on: true}, fakeListener{}, &fakeRelays{}),
			err:      boom,
		},
		{
			name:     "listener failure",
			provider: providerCodex,
			injector: New(fakeServers{}, fakeSwitch{on: true}, fakeListener{err: boom}, &fakeRelays{}),
			err:      boom,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := newRig(t, tc.provider, nil).request
			got, err := tc.injector.Inject(context.Background(), request)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, Injection{}, got)
		})
	}
}

func TestInjectorRunnerTokens(t *testing.T) {
	r := newRig(t, providerCodex, []string{"crw_git"})
	got, err := r.injector.Inject(context.Background(), r.request)
	require.NoError(t, err)
	token := strings.TrimPrefix(got.Env[0], codexTokenEnv+"=")

	id, err := r.injector.VerifyRunner(token, "crw_git")
	require.NoError(t, err)
	require.Equal(t, "runner-1", id)

	_, err = r.injector.VerifyRunner(token, "crw_other")
	require.ErrorIs(t, err, ErrNotFound)

	_, err = r.injector.VerifyRelay(token, "crw")
	require.ErrorIs(t, err, ErrUnauthorized)

	require.NoError(t, r.injector.Release("runner-1", r.request.TmpDir))
	_, err = r.injector.VerifyRunner(token, "crw")
	require.ErrorIs(t, err, ErrUnauthorized)
}

func TestInjectorReleaseRemovesConfigAndRelayToken(t *testing.T) {
	r := newRig(t, providerClaude, nil)
	_, err := r.injector.Inject(context.Background(), r.request)
	require.NoError(t, err)
	config := filepath.Join(r.request.TmpDir, claudeConfigFile)
	require.FileExists(t, config)

	hermes := r.request
	hermes.ProviderID = providerHermes
	_, err = r.injector.Inject(context.Background(), hermes)
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(hermes.RelayDir, hermes.RelayID+relayTokenSuffix))
	require.NoError(t, err)
	_, err = r.injector.VerifyRelay(string(raw), "crw")
	require.NoError(t, err)

	require.NoError(t, r.injector.Release(r.request.RunnerID, r.request.TmpDir))
	require.NoFileExists(t, config)
	_, err = r.injector.VerifyRelay(string(raw), "crw")
	require.ErrorIs(t, err, ErrUnauthorized)
	require.NoError(t, r.injector.Release(r.request.RunnerID, r.request.TmpDir))
}

func TestInjectorMintRunnerToken(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		servers  []string
	}{
		{name: "claude keeps the minted token", provider: providerClaude, servers: []string{"crw_ext"}},
		{name: "codex keeps the minted token", provider: providerCodex, servers: []string{"crw_ext"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.provider, tc.servers)
			minted, err := r.injector.MintRunnerToken(r.request.RunnerID)
			require.NoError(t, err)

			_, err = r.injector.VerifyRunner(minted, "crw")
			require.ErrorIs(t, err, ErrNotFound)

			_, err = r.injector.Inject(context.Background(), r.request)
			require.NoError(t, err)

			requireRunnerServers(t, r, minted, append([]string{"crw"}, tc.servers...))
		})
	}
}

func TestInjectorVerifyHook(t *testing.T) {
	r := newRig(t, providerClaude, nil)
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
		{name: "token of another runner", token: other, id: "runner-1", err: ErrUnauthorized},
		{name: "malformed", token: "bad", id: "runner-1", err: ErrUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, r.injector.VerifyHook(tc.token, tc.id), tc.err)
		})
	}
}

func TestInjectorMintRunnerTokenIsRevokedWithTheRunner(t *testing.T) {
	r := newRig(t, providerClaude, nil)
	minted, err := r.injector.MintRunnerToken(r.request.RunnerID)
	require.NoError(t, err)

	require.NoError(t, r.injector.Release(r.request.RunnerID, r.request.TmpDir))

	_, err = r.injector.VerifyRunner(minted, "crw")
	require.ErrorIs(t, err, ErrUnauthorized)
}

func TestInjectorMintRelayTokenOpensNoServerUntilInjected(t *testing.T) {
	r := newRig(t, providerHermes, []string{"crw_ext"})

	minted, err := r.injector.MintRelayToken("relay-1")
	require.NoError(t, err)

	relayID, err := r.injector.VerifyRelay(minted, "crw")
	require.ErrorIs(t, err, ErrNotFound)
	require.Empty(t, relayID)
	_, err = r.injector.VerifyRelay("relay-1.forged", "crw")
	require.ErrorIs(t, err, ErrUnauthorized)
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
