package inject

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"
)

func TestJSONFileInjection(t *testing.T) {
	cases := []struct {
		name       string
		extensions []string
		allow      []string
	}{
		{name: "core only", allow: []string{"mcp__crw__*"}},
		{
			name:       "core and extensions",
			extensions: []string{"crw_git", "crw_docs"},
			allow:      []string{"mcp__crw__*", "mcp__crw_git__*", "mcp__crw_docs__*"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, "claude", tc.extensions)
			got, err := r.injector.Inject(context.Background(), r.request)
			require.NoError(t, err)

			path := filepath.Join(r.request.TmpDir, "mcp.json")
			require.Equal(t, []string{"--mcp-config", path}, got.Args)
			require.Equal(t, tc.allow, got.Allow)
			require.Empty(t, got.Env)

			info, err := os.Stat(path)
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

			raw, err := os.ReadFile(path)
			require.NoError(t, err)
			var config struct {
				Servers map[string]mcpspec.JSON `json:"mcpServers"`
			}
			require.NoError(t, json.Unmarshal(raw, &config))
			require.Len(t, config.Servers, len(tc.allow))

			core := config.Servers["crw"]
			require.Equal(t, "http", core.Type)
			require.Equal(t, "http://127.0.0.1:7000/v1/runners/runner-1/mcp/crw", core.URL)
			require.True(t, core.AlwaysLoad)
			require.Zero(t, core.Timeout)

			token := core.Headers["Authorization"][len("Bearer "):]
			_, err = r.injector.VerifyRunner(token, "crw")
			require.NoError(t, err)
			requireExtensionEntries(t, config.Servers, tc.extensions, core.Headers)
		})
	}
}

func requireExtensionEntries(
	t *testing.T,
	servers map[string]mcpspec.JSON,
	names []string,
	headers map[string]string,
) {
	t.Helper()
	for _, name := range names {
		require.Equal(t, 600000, servers[name].Timeout)
		require.False(t, servers[name].AlwaysLoad)
		require.Equal(t, headers, servers[name].Headers)
	}
}

func TestConfigFlagsInjection(t *testing.T) {
	r := newRig(t, "codex", []string{"crw_git"})
	got, err := r.injector.Inject(context.Background(), r.request)
	require.NoError(t, err)

	want := []string{
		"-c", `mcp_servers.crw.url="http://127.0.0.1:7000/v1/runners/runner-1/mcp/crw"`,
		"-c", `mcp_servers.crw.bearer_token_env_var="CROWBAR_RUNNER_TOKEN"`,
		"-c", `mcp_servers.crw.default_tools_approval_mode="approve"`,
		"-c", `mcp_servers.crw_git.url="http://127.0.0.1:7000/v1/runners/runner-1/mcp/crw_git"`,
		"-c", `mcp_servers.crw_git.bearer_token_env_var="CROWBAR_RUNNER_TOKEN"`,
		"-c", `mcp_servers.crw_git.default_tools_approval_mode="approve"`,
		"-c", `mcp_servers.crw_git.tool_timeout_sec=600`,
		"-c", `features.mcp_tool_list_changed=true`,
	}
	require.Equal(t, want, got.Args)
	require.Len(t, got.Env, 1)
	require.True(t, strings.HasPrefix(got.Env[0], "CROWBAR_RUNNER_TOKEN="))
	token := strings.TrimPrefix(got.Env[0], "CROWBAR_RUNNER_TOKEN=")
	for _, arg := range got.Args {
		require.NotContains(t, arg, token)
	}
	_, err = r.injector.VerifyRunner(token, "crw_git")
	require.NoError(t, err)
}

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
			require.Equal(t, []mcpspec.ShimEnv{{Name: "CROWBAR_HOME", Value: r.request.CrowbarHome}}, got.Servers[0].Env)
		})
	}
}

func requireShimsVerify(
	t *testing.T,
	injector Service,
	shims []mcpspec.Shim,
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

	later := newInjector(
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
