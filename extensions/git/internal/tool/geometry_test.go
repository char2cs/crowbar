package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestScopeSilencesFilesPastTheRangeBudget(t *testing.T) {
	built := newRig()
	scope := changedFiles(160)
	for index := range scope.Outline {
		scope.Outline[index].Hunks = []tool.Hunk{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}}
	}
	built.scopes.scope = scope
	got := built.text(t, tool.NameScope, `{"limit":160,"offset":0}`)
	contains(t, got, "Showing all 160 changed files.\nChanged line ranges are listed for the first 150 files below; the last 10 have none listed — call get_review_scope with offset=150 for theirs.\n")
}

func TestScopeCapsRangesPerFile(t *testing.T) {
	hunks := make([]tool.Hunk, 0, 8)
	for index := range 8 {
		hunks = append(hunks, tool.Hunk{NewStart: 10*index + 1, NewLines: 2})
	}
	built := newRig()
	built.scopes.scope = tool.Scope{
		Base:    "b",
		Files:   []tool.ScopeFile{{Path: "a.go", Status: "M"}},
		Outline: []tool.FileOutline{{Path: "a.go", Hunks: hunks}},
	}
	contains(t, built.text(t, tool.NameScope, `{}`), "    right 1-2, 11-12, 21-22, 31-32, 41-42, 51-52 (+2 more)\n")
}
