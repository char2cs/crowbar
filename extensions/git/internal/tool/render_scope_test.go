package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestScopeShowsLeftAndRightGroupsPerFile(t *testing.T) {
	tests := []struct {
		name  string
		hunks []tool.Hunk
		want  string
	}{
		{"both sides", []tool.Hunk{{OldStart: 4, OldLines: 1, NewStart: 4, NewLines: 2}}, "    right 4-5  left 4-4\n"},
		{"deletion only", []tool.Hunk{{OldStart: 9, OldLines: 3}}, "    left 9-11\n"},
		{"addition only", []tool.Hunk{{NewStart: 2, NewLines: 1}}, "    right 2-2\n"},
		{"empty hunks carry no range", []tool.Hunk{{OldStart: 1, NewStart: 1}}, "    (no changed lines in this diff — this file cannot carry an anchored comment)\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.scopes.scope = tool.Scope{
				Base:    "b",
				Files:   []tool.ScopeFile{{Path: "a.go", Status: "M"}},
				Outline: []tool.FileOutline{{Path: "a.go", Hunks: tc.hunks}},
			}
			contains(t, built.text(t, tool.NameScope, `{}`), "M  +0  -0  a.go\n"+tc.want)
		})
	}
}
