package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseInvocation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want Invocation
	}{
		{name: "version", args: []string{"--version"}, want: Invocation{Version: true}},
		{name: "plugin", args: []string{"plugin", "list"}, want: Invocation{Plugin: true}},
		{
			name: "fresh session",
			args: []string{"--settings", "s.json", "--session-id", "abc", "--mcp-config", "m.json", "--", "hello", "world"},
			want: Invocation{Settings: "s.json", SessionID: "abc", MCPConfig: "m.json", Prompt: "hello\n\nworld"},
		},
		{name: "resume", args: []string{"--resume", "old"}, want: Invocation{Resume: "old"}},
		{name: "flag without value", args: []string{"--resume"}, want: Invocation{}},
		{name: "empty", args: nil, want: Invocation{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ParseInvocation(tc.args))
		})
	}
}
