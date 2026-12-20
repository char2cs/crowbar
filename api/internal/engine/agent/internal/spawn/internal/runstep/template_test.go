package runstep_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"

	"github.com/stretchr/testify/assert"
)

func TestExpand(t *testing.T) {
	tests := []struct {
		name string
		text string
		ctx  template.Values
		want string
	}{
		{
			name: "declared placeholders",
			text: "{tmp}|{id}|{cwd}|{crowbar}|{segid}|{provider}|{project_id}",
			ctx: template.Values{
				Tmp: "/tmp/seg", ID: "s1", Cwd: "/work", CrowbarBin: "/bin/crowbar",
				Segid: "seg", Provider: "claude", ProjectID: "p",
			},
			want: "/tmp/seg|s1|/work|/bin/crowbar|seg|claude|p",
		},
		{
			name: "unknown placeholders stay literal",
			text: "{not_a_token}",
			want: "{not_a_token}",
		},
		{
			name: "replacement text is not rescanned",
			text: "{message}",
			ctx:  template.Values{Message: "{cwd}", Cwd: "/secret"},
			want: "{cwd}",
		},
		{
			name: "permission variables",
			text: "{permission.mode}",
			ctx:  template.Values{PermissionVars: map[string]string{"mode": "plan"}},
			want: "plan",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, runstep.Expand(tc.text, tc.ctx))
		})
	}
}
