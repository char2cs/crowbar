package grant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestCapabilityNames(t *testing.T) {
	tests := []struct {
		name string
		got  grant.Capability
		want string
	}{
		{name: "process", got: grant.Process("gh"), want: "process:gh"},
		{name: "net", got: grant.Net("github.com"), want: "net:github.com"},
		{name: "use", got: grant.Use("crowbar:forge/hosting"), want: "use:crowbar:forge/hosting"},
		{name: "fs read", got: grant.FSRead, want: "fs:read"},
		{name: "fs read-write", got: grant.FSReadWrite, want: "fs:read-write"},
		{name: "agents", got: grant.AgentsStart, want: "agents:start"},
		{name: "mcp", got: grant.MCP, want: "mcp"},
		{name: "secret", got: grant.Secret, want: "secret"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, string(tt.got))
		})
	}
}
