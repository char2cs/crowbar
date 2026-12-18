package capability_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

func TestCapabilityNames(t *testing.T) {
	tests := []struct {
		name string
		got  capability.Permission
		want string
	}{
		{name: "process", got: capability.Process("gh"), want: "process:gh"},
		{name: "net", got: capability.Net("github.com"), want: "net:github.com"},
		{name: "use", got: capability.Use("crowbar:forge/hosting"), want: "use:crowbar:forge/hosting"},
		{name: "fs read", got: capability.FSRead, want: "fs:read"},
		{name: "fs read-write", got: capability.FSReadWrite, want: "fs:read-write"},
		{name: "agents", got: capability.AgentsStart, want: "agents:start"},
		{name: "mcp", got: capability.MCP, want: "mcp"},
		{name: "secret", got: capability.Secret, want: "secret"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, string(tt.got))
		})
	}
}
