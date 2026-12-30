package permission_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/permission"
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
		{"any program", "[{process: any}]", permission.Grants{ProcessAny: true}},
		{"any address", "[{net: any}]", permission.Grants{NetAny: true}},
		{"a host called any stays a host", "[{net: [any]}]", permission.Grants{Net: []string{"any"}}},
		{"agents in the background", "[{agents: background}]", permission.Grants{Agents: permission.AgentsBackground}},
		{"reading threads", "[{threads: read}]", permission.Grants{Threads: permission.ThreadsRead}},
		{"returning from a browser", "[web-return]", permission.Grants{WebReturn: true}},
		{"any use", `[{use: "*"}]`, permission.Grants{Use: permission.UseAny}},
		{"instructions", "[instructions]", permission.Grants{Instructions: true}},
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
		{"web-return twice", "[web-return, web-return]", "grants[1]", "is granted twice"},
		{"instructions twice", "[instructions, instructions]", "grants[1]", "is granted twice"},
		{"process any twice", "[{process: any}, {process: any}]", "grants.process", "is granted twice"},
		{"programs after any", "[{process: any}, {process: {}}]", "grants.process", "is granted twice"},
		{"any after programs", "[{process: {}}, {process: any}]", "grants.process", "is granted twice"},
		{"net any twice", "[{net: any}, {net: any}]", "grants.net", "is granted twice"},
		{"hosts after any", "[{net: any}, {net: [a]}]", "grants.net", "is granted twice"},
		{"any after hosts", "[{net: [a]}, {net: any}]", "grants.net", "is granted twice"},
		{"agents both ways", "[{agents: start}, {agents: background}]", "grants.agents", "is granted twice"},
		{"unknown agents", "[{agents: any}]", "grants.agents", "must be one of start | background"},
		{"threads write", "[{threads: write}]", "grants.threads", "must be one of read"},
		{"threads twice", "[{threads: read}, {threads: read}]", "grants.threads", "is granted twice"},
		{"threads as a flag", "[threads]", "grants[0]", `unknown grant "threads"`},
		{"use one interface", `[{use: "a:b/c"}]`, "grants.use", "must be one of *"},
		{"use as a list", `[{use: ["*"]}]`, "grants.use", "must be a scalar"},
		{"use twice", `[{use: "*"}, {use: "*"}]`, "grants.use", "is granted twice"},
		{"web-return with a value", "[{web-return: yes}]", "grants.web-return", `unknown grant "web-return"`},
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

func TestAnyIsOnlyThePlainWord(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		key  string
	}{
		{"an alias named any is not any program", "[{fs: &any read}, {process: *any}]", "grants.process"},
		{"an alias named any is not any address", "[{fs: &any read}, {net: *any}]", "grants.net"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got permission.Grants

			err := yaml.Unmarshal([]byte(tt.yaml), &got)

			var bad refuse.BadPackage
			require.ErrorAs(t, err, &bad)
			assert.Contains(t, bad.Key, tt.key)
		})
	}
}
