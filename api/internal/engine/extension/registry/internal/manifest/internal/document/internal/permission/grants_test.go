package permission_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func TestGrantsUnmarshal(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want permission.Grants
	}{
		{"flags", "[mcp, secret]", permission.Grants{MCP: true, Secret: true}},
		{"net hosts", "[{net: [a.com, b.com]}]", permission.Grants{Net: []string{"a.com", "b.com"}}},
		{"filesystem", "[{fs: read-write}]", permission.Grants{FS: permission.FSReadWrite}},
		{"agents", "[{agents: start}]", permission.Grants{Agents: permission.AgentsStart}},
		{"process template", "[{process: {git: {program: git, deny-args: [--x]}}}]", permission.Grants{Process: map[string]permission.ProcessTemplate{"git": {Program: "git", DenyArgs: []string{"--x"}}}}},
		{"empty", "[]", permission.Grants{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got permission.Grants

			require.NoError(t, yaml.Unmarshal([]byte(tt.yaml), &got))

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGrantsUnmarshalRejects(t *testing.T) {
	tests := []struct {
		name   string
		yaml   string
		key    string
		reason string
	}{
		{"not a list", "mcp", "grants", "must be a list"},
		{"unknown flag", "[wifi]", "grants[0]", "unknown grant \"wifi\""},
		{"unknown kind", "[{wifi: on}]", "grants.wifi", "unknown grant \"wifi\""},
		{"mcp twice", "[mcp, mcp]", "grants[1]", "is granted twice"},
		{"secret twice", "[secret, secret]", "grants[1]", "is granted twice"},
		{"shape", "[{fs: read, net: [a]}]", "grants[0]", "must be a name or a single-key map"},
		{"net twice", "[{net: [a]}, {net: [b]}]", "grants.net", "is granted twice"},
		{"process twice", "[{process: {}}, {process: {}}]", "grants.process", "is granted twice"},
		{"fs not scalar", "[{fs: [read]}]", "grants.fs", "must be a scalar"},
		{"fs twice", "[{fs: read}, {fs: read-write}]", "grants.fs", "is granted twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got permission.Grants

			err := yaml.Unmarshal([]byte(tt.yaml), &got)

			var bad refuse.BadPackage
			require.ErrorAs(t, err, &bad)
			assert.Equal(t, tt.key, bad.Key)
			assert.Equal(t, tt.reason, bad.Reason)
		})
	}
}
