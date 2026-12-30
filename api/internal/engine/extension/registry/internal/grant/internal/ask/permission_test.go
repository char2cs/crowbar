package ask_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
)

func TestCapabilityNames(t *testing.T) {
	tests := []struct {
		name string
		got  ask.Permission
		want string
	}{
		{name: "process", got: ask.Process("gh"), want: "process:gh"},
		{name: "net", got: ask.Net("github.com"), want: "net:github.com"},
		{name: "use", got: ask.Use("crowbar:forge/hosting"), want: "use:crowbar:forge/hosting"},
		{name: "fs read", got: ask.FSRead, want: "fs:read"},
		{name: "fs read-write", got: ask.FSReadWrite, want: "fs:read-write"},
		{name: "agents", got: ask.AgentsStart, want: "agents:start"},
		{name: "mcp", got: ask.MCP, want: "mcp"},
		{name: "secret", got: ask.Secret, want: "secret"},
		{name: "any process", got: ask.ProcessAny, want: "process:*"},
		{name: "any address", got: ask.NetAny, want: "net:*"},
		{name: "any use", got: ask.UseAny, want: "use:*"},
		{name: "agents in the background", got: ask.AgentsBackground, want: "agents:background"},
		{name: "reading threads", got: ask.ThreadsRead, want: "threads:read"},
		{name: "web return", got: ask.WebReturn, want: "web-return"},
		{name: "instructions", got: ask.Instructions, want: "instructions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, string(tt.got))
		})
	}
}

func TestNamesInterface(t *testing.T) {
	tests := []struct {
		name string
		held ask.Permission
		want bool
	}{
		{name: "one interface", held: ask.Use("crowbar:forge/hosting"), want: true},
		{name: "any interface", held: ask.UseAny},
		{name: "another capability", held: ask.MCP},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.held.NamesInterface())
		})
	}
}
