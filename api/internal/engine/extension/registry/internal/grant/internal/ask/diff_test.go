package ask_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

func TestDiff(t *testing.T) {
	base := ask.Request{
		Capabilities: []capability.Permission{capability.MCP},
		Templates: map[string]ask.Template{
			"git": {Program: "git", DenyArgs: []string{"-a", "-b"}, AllowConfig: []string{"x=1", "y=2"}, Env: []string{"A", "B"}},
		},
		Tools: []ask.Tool{{Name: "one", Description: "d", Schema: "s"}, {Name: "two"}},
	}
	tests := []struct {
		name string
		next ask.Request
		want ask.Change
	}{
		{name: "identical", next: base, want: ask.Change{}},
		{
			name: "reordered lists are the same template",
			next: ask.Request{
				Capabilities: []capability.Permission{capability.MCP},
				Templates: map[string]ask.Template{
					"git": {Program: "git", DenyArgs: []string{"-b", "-a"}, AllowConfig: []string{"y=2", "x=1"}, Env: []string{"B", "A"}},
				},
				Tools: []ask.Tool{{Name: "two"}, {Name: "one", Description: "d", Schema: "s"}},
			},
			want: ask.Change{},
		},
		{
			name: "everything new is reported sorted",
			next: ask.Request{
				Capabilities: []capability.Permission{capability.Secret, capability.MCP, capability.Net("b.com"), capability.Net("a.com")},
				Templates: map[string]ask.Template{
					"git": base.Templates["git"],
					"zed": {Program: "zed"},
					"gh":  {Program: "gh"},
				},
				Tools: append([]ask.Tool{{Name: "zz"}, {Name: "aa"}}, base.Tools...),
			},
			want: ask.Change{
				Grants:    []capability.Permission{"net:a.com", "net:b.com", "secret"},
				Templates: []string{"gh", "zed"},
				Tools:     []string{"aa", "zz"},
			},
		},
		{
			name: "removals are not changes",
			next: ask.Request{},
			want: ask.Change{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ask.Diff(base, tt.next)

			require.Equal(t, tt.want, got)
			require.Equal(t, len(tt.want.Grants)+len(tt.want.Templates)+len(tt.want.Tools) == 0, got.Empty())
		})
	}
}
