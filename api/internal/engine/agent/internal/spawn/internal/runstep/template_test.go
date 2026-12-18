package runstep_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestExpand(t *testing.T) {
	tests := []struct {
		name string
		text string
		ctx  model.TemplateCtx
		want string
	}{
		{
			name: "declared placeholders",
			text: "{tmp}|{id}|{cwd}|{crowbar}|{segid}|{provider}|{project_id}",
			ctx: model.TemplateCtx{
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
			ctx:  model.TemplateCtx{Message: "{cwd}", Cwd: "/secret"},
			want: "{cwd}",
		},
		{
			name: "permission variables",
			text: "{permission.mode}",
			ctx:  model.TemplateCtx{PermissionVars: map[string]string{"mode": "plan"}},
			want: "plan",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, runstep.Expand(tc.text, tc.ctx))
		})
	}
}
