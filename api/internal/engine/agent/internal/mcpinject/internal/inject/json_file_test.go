package inject

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/server"

	"github.com/stretchr/testify/require"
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
				Servers map[string]server.JsonServer `json:"mcpServers"`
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
	servers map[string]server.JsonServer,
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
