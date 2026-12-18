package render_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
)

func TestScopeShowsLeftAndRightGroupsPerFile(t *testing.T) {
	tests := []struct {
		name  string
		hunks []filescope.Hunk
		want  string
	}{
		{"both sides", []filescope.Hunk{{OldStart: 4, OldLines: 1, NewStart: 4, NewLines: 2}}, "    right 4-5  left 4-4\n"},
		{"deletion only", []filescope.Hunk{{OldStart: 9, OldLines: 3}}, "    left 9-11\n"},
		{"addition only", []filescope.Hunk{{NewStart: 2, NewLines: 1}}, "    right 2-2\n"},
		{"empty hunks carry no range", []filescope.Hunk{{OldStart: 1, NewStart: 1}}, "    (no changed lines in this diff — this file cannot carry an anchored comment)\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.scopes.scope = filescope.Scope{
				Base:    "b",
				Files:   []filescope.ScopeFile{{Path: "a.go", Status: "M"}},
				Outline: []filescope.FileOutline{{Path: "a.go", Hunks: tc.hunks}},
			}
			contains(t, built.text(t, invoke.NameScope, `{}`), "M  +0  -0  a.go\n"+tc.want)
		})
	}
}
