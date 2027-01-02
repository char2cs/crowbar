package main

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"
)

func TestToolServersReadTheCommandLineAndTheEnvironment(t *testing.T) {
	env := map[string]string{"TOKEN": "tok"}
	lookup := func(
		name string,
	) (
		string,
		bool,
	) {
		value, found := env[name]
		return value, found
	}
	tests := []struct {
		name string
		args []string
		want rpc.MCPConfig
	}{
		{name: "no servers", args: []string{"app-server", "-c", "model=\"m\""}, want: rpc.MCPConfig{}},
		{
			name: "a server with its token",
			args: []string{
				"app-server",
				"-c", `mcp_servers.crw.url="http://h/mcp/crw"`,
				"-c", `mcp_servers.crw.bearer_token_env_var="TOKEN"`,
				"-c", `mcp_servers.crw.default_tools_approval_mode="approve"`,
			},
			want: rpc.MCPConfig{"crw": {URL: "http://h/mcp/crw", Headers: map[string]string{"Authorization": "Bearer tok"}}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, toolServers(tc.args, lookup))
		})
	}
}
