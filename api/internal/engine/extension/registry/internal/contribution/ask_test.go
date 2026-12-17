package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestAsk_Capabilities(t *testing.T) {
	tests := []struct {
		name  string
		edits []edit
		want  []grant.Capability
	}{
		{
			name: "as declared",
			want: []grant.Capability{
				grant.Process("gh"), grant.Process("git"), grant.Process("glab"),
				grant.Net("avatars.githubusercontent.com"),
				grant.FSReadWrite, grant.AgentsStart, grant.MCP,
			},
		},
		{
			name: "read access and secret",
			edits: []edit{
				{old: "  - fs: read-write\n", replacement: "  - fs: read\n  - secret\n"},
				{old: "  - agents: start\n", replacement: ""},
				{old: "  - mcp\n", replacement: ""},
			},
			want: []grant.Capability{
				grant.Process("gh"), grant.Process("git"), grant.Process("glab"),
				grant.Net("avatars.githubusercontent.com"),
				grant.FSRead, grant.Secret,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ask := read(t, tt.edits...)

			assert.Equal(t, tt.want, ask.Capabilities)
		})
	}
}

func TestAsk_Templates(t *testing.T) {
	got, ask := read(t)

	want := grant.Template{
		Program:     "git",
		DenyArgs:    []string{"-c", "--upload-pack", "--receive-pack", "--exec", "--config-env"},
		AllowConfig: []string{"core.quotePath=false"},
		Env:         []string{"GIT_OPTIONAL_LOCKS"},
	}
	require.Len(t, ask.Templates, 3)
	assert.Equal(t, want, ask.Templates["git"])
	assert.Equal(t, ask.Templates, got.Templates)
	assert.Equal(t, "gh", ask.Templates["gh"].Program)
}

func TestAsk_Tools(t *testing.T) {
	_, ask := read(t)

	require.Len(t, ask.Tools, 8)
	assert.Equal(t, "branch_out", ask.Tools[0].Name)
	assert.Equal(t, "schema:tools/branch_out.schema.json", ask.Tools[0].Schema)
}
