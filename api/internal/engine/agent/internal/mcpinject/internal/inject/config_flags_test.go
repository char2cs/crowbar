package inject

import (
	"context"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/relay"

	"github.com/stretchr/testify/require"
)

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

var _ relay.RelayServers = (*relay.RelayBindings)(nil)
