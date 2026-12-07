package grant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestDiff(t *testing.T) {
	base := grant.Ask{
		Capabilities: []grant.Capability{grant.MCP},
		Templates: map[string]grant.Template{
			"git": {Program: "git", DenyArgs: []string{"-a", "-b"}, AllowConfig: []string{"x=1", "y=2"}, Env: []string{"A", "B"}},
		},
		Tools: []grant.Tool{{Name: "one", Description: "d", Schema: "s"}, {Name: "two"}},
	}
	tests := []struct {
		name string
		next grant.Ask
		want grant.Change
	}{
		{name: "identical", next: base, want: grant.Change{}},
		{
			name: "reordered lists are the same template",
			next: grant.Ask{
				Capabilities: []grant.Capability{grant.MCP},
				Templates: map[string]grant.Template{
					"git": {Program: "git", DenyArgs: []string{"-b", "-a"}, AllowConfig: []string{"y=2", "x=1"}, Env: []string{"B", "A"}},
				},
				Tools: []grant.Tool{{Name: "two"}, {Name: "one", Description: "d", Schema: "s"}},
			},
			want: grant.Change{},
		},
		{
			name: "everything new is reported sorted",
			next: grant.Ask{
				Capabilities: []grant.Capability{grant.Secret, grant.MCP, grant.Net("b.com"), grant.Net("a.com")},
				Templates: map[string]grant.Template{
					"git": base.Templates["git"],
					"zed": {Program: "zed"},
					"gh":  {Program: "gh"},
				},
				Tools: append([]grant.Tool{{Name: "zz"}, {Name: "aa"}}, base.Tools...),
			},
			want: grant.Change{
				Grants:    []grant.Capability{"net:a.com", "net:b.com", "secret"},
				Templates: []string{"gh", "zed"},
				Tools:     []string{"aa", "zz"},
			},
		},
		{
			name: "removals are not changes",
			next: grant.Ask{},
			want: grant.Change{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := grant.Diff(base, tt.next)

			require.Equal(t, tt.want, got)
			require.Equal(t, len(tt.want.Grants)+len(tt.want.Templates)+len(tt.want.Tools) == 0, got.Empty())
		})
	}
}
