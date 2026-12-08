package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestExpandValue_RendersTheServerListIntoOneShimEntryEach(t *testing.T) {
	ctx := model.TemplateCtx{
		CrowbarBin: "/bin/crowbar", RelayID: "rel", RelayDir: "/relay",
		DaemonHost: "127.0.0.1:1", CrowbarHome: "/home/c",
	}
	block := map[string]any{"editor": map[string]any{"mcp_servers": "{mcp_servers}"}}
	entry := func(name string) map[string]any {
		return map[string]any{
			"name":    name,
			"command": "/bin/crowbar",
			"args": []any{
				"mcp", "--relay", "rel", "--server", name,
				"--token-file", "/relay/rel.token", "--host", "127.0.0.1:1",
			},
			"env": []any{map[string]any{"name": "CROWBAR_HOME", "value": "/home/c"}},
		}
	}
	tests := []struct {
		name    string
		servers []string
		want    []any
	}{
		{name: "crw first then extensions in order", servers: []string{"crw", "crw_git"}, want: []any{entry("crw"), entry("crw_git")}},
		{name: "one server", servers: []string{"crw"}, want: []any{entry("crw")}},
		{name: "none", servers: nil, want: []any{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := spawn.ExpandValue(block, ctx, tc.servers)

			assert.Equal(t, map[string]any{"editor": map[string]any{"mcp_servers": tc.want}}, got)
		})
	}
}

func TestExpandValue_ResumeBlockIsByteIdenticalForTheSameServers(t *testing.T) {
	ctx := model.TemplateCtx{CrowbarBin: "c", RelayID: "rel", RelayDir: "/r", RunnerToken: "first"}
	later := ctx
	later.RunnerToken = "second"
	servers := []string{"crw", "crw_git"}

	first := spawn.ExpandValue("{mcp_servers}", ctx, servers)
	second := spawn.ExpandValue("{mcp_servers}", later, servers)

	assert.Equal(t, first, second, "the block holds no token, so a resume after any restart matches")
}
