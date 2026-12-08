package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const configDocument = `{"mcpServers":{"crw":{"type":"http","url":"http://h/mcp/crw","headers":{"Authorization":"Bearer t"}}}}`

const stdioDocument = `{"mcpServers":{"crowbar":{"command":"/bin/crowbar","args":["mcp","--segment","s1"]}}}`

func TestLoadMCPConfig(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "mcp.json")
	require.NoError(t, os.WriteFile(file, []byte(configDocument), 0o600))
	want := MCPConfig{"crw": {Type: "http", URL: "http://h/mcp/crw", Headers: map[string]string{"Authorization": "Bearer t"}}}
	tests := []struct {
		name     string
		argument string
		want     MCPConfig
		wantErr  bool
	}{
		{name: "none", argument: "", want: MCPConfig{}},
		{name: "inline", argument: configDocument, want: want},
		{name: "a stdio server", argument: stdioDocument, want: MCPConfig{"crowbar": {Command: "/bin/crowbar", Args: []string{"mcp", "--segment", "s1"}}}},
		{name: "file", argument: file, want: want},
		{name: "missing file", argument: filepath.Join(dir, "nope.json"), wantErr: true},
		{name: "bad inline", argument: "{", wantErr: true},
		{name: "no servers", argument: "{}", want: MCPConfig{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LoadMCPConfig(tc.argument)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, got)
		})
	}
}
