package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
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
			assert.Equal(t, tc.want, spawn.Expand(tc.text, tc.ctx))
		})
	}
}

func TestExpandValue(t *testing.T) {
	ctx := model.TemplateCtx{Segid: "SEG"}
	tests := []struct {
		name  string
		value any
		want  any
	}{
		{name: "string", value: "id-{segid}", want: "id-SEG"},
		{name: "number untouched", value: 7, want: 7},
		{
			name:  "nested map and list",
			value: map[string]any{"a": []any{"{segid}", map[string]any{"b": "{segid}"}}},
			want:  map[string]any{"a": []any{"SEG", map[string]any{"b": "SEG"}}},
		},
		{name: "empty server list", value: "{mcp_servers}", want: []any{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, spawn.ExpandValue(tc.value, ctx, nil))
		})
	}
}
