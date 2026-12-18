package inject

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"

	"github.com/stretchr/testify/require"
)

func extensionNames(
	count int,
) (
	names []string,
) {
	names = make([]string, 0, count)
	for n := range count {
		names = append(names, fmt.Sprintf("crw_ext%02d", n))
	}
	return names
}

func TestHermesInjection(t *testing.T) {
	cases := []struct {
		name       string
		extensions int
		wantNames  int
	}{
		{name: "core only", extensions: 0, wantNames: 1},
		{name: "few extensions", extensions: 3, wantNames: 4},
		{name: "capped at sixteen", extensions: 20, wantNames: relayMaxNames},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, "hermes", extensionNames(tc.extensions))
			got, err := r.injector.Inject(context.Background(), r.request)
			require.NoError(t, err)
			require.Len(t, got.Servers, tc.wantNames)
			require.Equal(t, "crw", got.Servers[0].Name)
			require.Empty(t, got.Args)
			require.Len(t, r.relays.stored["relay-1"], tc.wantNames)

			tokenFile := filepath.Join(r.request.RelayDir, "relay-1.token")
			info, err := os.Stat(tokenFile)
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
			token, err := os.ReadFile(tokenFile)
			require.NoError(t, err)
			requireShimsVerify(t, r.injector, got.Servers, string(token))
			require.Equal(t, []string{
				"mcp", "--relay", "relay-1", "--server", "crw",
				"--token-file", tokenFile, "--host", "unix:///sock",
			}, got.Servers[0].Args)
			require.Equal(t, []spec.ShimEnv{{Name: "CROWBAR_HOME", Value: r.request.CrowbarHome}}, got.Servers[0].Env)
		})
	}
}

func requireShimsVerify(
	t *testing.T,
	injector *Injector,
	shims []spec.Shim,
	token string,
) {
	t.Helper()
	for _, shim := range shims {
		require.NotContains(t, shim.Args, token)
		_, err := injector.VerifyRelay(token, shim.Name)
		require.NoError(t, err)
	}
}

func TestHermesResumeBlockIsStable(t *testing.T) {
	r := newRig(t, "hermes", []string{"crw_git"})
	first, err := r.injector.Inject(context.Background(), r.request)
	require.NoError(t, err)

	later := New(
		fakeServers{names: []string{"crw_git", "crw_docs"}},
		fakeSwitch{on: true},
		fakeListener{},
		r.relays,
		newWires(),
	)
	second, err := later.Inject(context.Background(), r.request)
	require.NoError(t, err)
	require.Equal(t, first.Servers, second.Servers)
}

func TestHermesRelayStoreFailures(t *testing.T) {
	r := newRig(t, "hermes", nil)
	r.relays.err = fmt.Errorf("down")
	_, err := r.injector.Inject(context.Background(), r.request)
	require.Error(t, err)
}
